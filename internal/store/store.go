// Package store opens a t7kb.db and serves hybrid retrieval over it:
// FTS5 BM25 + cosine over precomputed embeddings, fused with RRF.
package store

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"

	_ "modernc.org/sqlite" // pure-Go SQLite driver (no cgo); FTS5 compiled in
)

// RRFK is the Reciprocal Rank Fusion constant (matches query_kb.py).
const RRFK = 60

// Pool is the per-retriever candidate count fused before truncating to limit.
const Pool = 50

// bm25Weight scales BM25's RRF points against the vector's when both lists
// have hits. At equal weights a document in both lists, however low in each,
// outranked the vector's first hit alone (2/110 > 1/61); at 0.75 that hit wins
// (1/61 > 1.75/110). Scored against internal/cli TestRetrievalQuality
// (docs/retrieval-experiments.md): 46 of 55 questions get a key document in
// the top 5 instead of 42. A search with one list alone (--bm25, --vector, the
// any-word fallback) has nothing to balance and keeps plain RRF scores.
const bm25Weight = 0.75

// titleWeight: a BM25 match in the title counts this much over one in the
// body (the summary half as much). Reference pages are short with precise
// titles ("PlayFXOnTag (GSC)", "Wallbuy 0 Fix") and lost to long threads and
// scripts repeating the words. Scored against internal/cli TestRetrievalQuality
// (docs/retrieval-quality.md): it brings one more tuning query's key into the top 5
// and leaves the blind held-out set unchanged.
//
// Reliability stays a tiebreak only. Weighting the fused score by it
// (1 + w*(reliability - 0.5), w = 0.25) won on the tuning set — which leans on
// "what is the API for…" questions — and lost on the held-out one (key@5 0.83
// -> 0.78), where the best answers are often community threads it pushed down.
const titleWeight = 10.0

// Store is a read-only handle to a t7kb.db.
type Store struct {
	db *sql.DB

	srcMu   sync.Mutex // guards srcList
	srcList []string   // sources(): the distinct sources, once a read worked

	vecOn     bool       // EnableVectorIndex: score an in-memory copy of the vectors
	vecMu     sync.Mutex // guards vecIx and vecLoaded
	vecLoaded bool       // vectorIndex() tried a load since the last ReleaseVectors
	vecIx     *vecIndex
}

// Hit is one fused search result.
type Hit struct {
	DocID       string
	Title       string
	Source      string
	Score       float64 // fused RRF score (higher = better)
	Reliability float64
	Snippet     string
	Code        bool // listed in Search's code part, after the pages
}

// Doc is a full document body.
type Doc struct {
	DocID       string
	Source      string
	Title       string
	Summary     string
	Body        string
	URL         string
	ContentPath string
	Themes      string
	Metadata    string
	SourceType  string
	Reliability float64
}

// Open opens the database at path in read-only mode.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

// Close releases the handle.
func (s *Store) Close() error { return s.db.Close() }

// SearchHybrid fuses BM25 and vector rankings with RRF, applies reliability as
// a tiebreak, and returns the top `limit` hits. qvec may be nil/empty (or
// a different dimension than the db) — then it's BM25-only.
//
// sources, if given, restricts the search to those sources (exact names, see
// ResolveSources): both retrievers then rank within them, rather than the top
// of the whole corpus being filtered afterwards.
func (s *Store) SearchHybrid(ctx context.Context, query string, qvec []float32, limit int, sources ...string) ([]Hit, error) {
	only := sourceSet(sources)
	match := ftsQuery(query)
	bm25, err := s.bm25Rank(ctx, match, Pool, only)
	if err != nil {
		return nil, err
	}
	vec, err := s.vectorRank(ctx, qvec, Pool, only)
	if err != nil {
		return nil, err
	}
	return s.fuse(ctx, limit, match, bm25, vec)
}

// codeSlots is how many of limit results Search keeps for code and data
// files: 3 of 10.
func codeSlots(limit int) int { return limit * 3 / 10 }

// Search is the search t7kb serves. With sources, it is SearchHybrid. Without,
// it ranks two parts of the corpus apart, with SearchHybrid's fusion in each:
// the pages (guides, threads, docs, the API reference, videos) and the code
// and data files (codeSources). Its hits list the best pages, then the best
// code files, marked Code: codeSlots(limit) of them, fewer when the code part
// has fewer hits, more when the pages can't fill the rest.
//
// Code files hold over half the corpus's vectors. In one list with the pages,
// they took the slots of the guides that answer a question; apart, the right
// page stays among 10 results as often, and the code slots add a useful file
// for many more questions (docs/retrieval-experiments.md).
func (s *Store) Search(ctx context.Context, query string, qvec []float32, limit int, sources ...string) ([]Hit, error) {
	if len(sources) > 0 || limit <= 0 {
		return s.SearchHybrid(ctx, query, qvec, limit, sources...)
	}
	all, err := s.sources(ctx)
	if err != nil {
		return nil, err
	}
	pageSet, codeSet := map[string]bool{}, map[string]bool{}
	for _, src := range all {
		if codeSources[src] {
			codeSet[src] = true
		} else {
			pageSet[src] = true
		}
	}
	if len(pageSet) == 0 || len(codeSet) == 0 {
		return s.SearchHybrid(ctx, query, qvec, limit) // one part only: nothing to keep apart
	}
	match := ftsQuery(query)
	bmPages, err := s.bm25Rank(ctx, match, Pool, pageSet)
	if err != nil {
		return nil, err
	}
	bmCode, err := s.bm25Rank(ctx, match, Pool, codeSet)
	if err != nil {
		return nil, err
	}
	vecPages, vecCode, err := s.vectorRankSplit(ctx, qvec, Pool, codeSet)
	if err != nil {
		return nil, err
	}
	pages, err := s.fuse(ctx, limit, match, bmPages, vecPages)
	if err != nil {
		return nil, err
	}
	code, err := s.fuse(ctx, limit, match, bmCode, vecCode)
	if err != nil {
		return nil, err
	}
	nPages := min(len(pages), limit-min(len(code), codeSlots(limit)))
	code = code[:min(len(code), limit-nPages)]
	for i := range code {
		code[i].Code = true
	}
	return append(pages[:nPages], code...), nil
}

// fuse is SearchHybrid's fusion of one BM25 and one vector ranking. BM25 is
// weighted bm25Weight against the vector; a keyword-only search has nothing
// to balance and keeps plain RRF scores.
func (s *Store) fuse(ctx context.Context, limit int, match string, bm25, vec []rankItem) ([]Hit, error) {
	w := bm25Weight
	if len(vec) == 0 {
		w = 1
	}
	return s.hits(ctx, limit, ranking{items: bm25, weight: w, match: match}, ranking{items: vec, weight: 1})
}

// SearchAnyWord ranks by BM25 the documents that hold any word of the query:
// a keyword-only search of a question finds no document holding every word.
func (s *Store) SearchAnyWord(ctx context.Context, query string, limit int, sources ...string) ([]Hit, error) {
	match := ftsAnyQuery(query)
	bm25, err := s.bm25Rank(ctx, match, Pool, sourceSet(sources))
	if err != nil {
		return nil, err
	}
	return s.hits(ctx, limit, ranking{items: bm25, weight: 1, match: match})
}

// hits fuses the rankings into the top limit hits, reliability breaking ties.
// A hit a BM25 ranking found shows its BM25 snippet, the words it matched;
// one only the vector found shows its best chunk.
func (s *Store) hits(ctx context.Context, limit int, rankings ...ranking) ([]Hit, error) {
	fused, snippet := rrfFuse(rankings...)
	if len(fused) == 0 {
		return nil, nil
	}

	docIDs := make([]string, 0, len(fused))
	for d := range fused {
		docIDs = append(docIDs, d)
	}
	rel, title, source, err := s.meta(ctx, docIDs)
	if err != nil {
		return nil, err
	}
	sortByFusedScore(docIDs, fused, rel)
	if limit > 0 && len(docIDs) > limit {
		docIDs = docIDs[:limit]
	}
	if err := s.bm25Snippets(ctx, docIDs, snippet, rankings); err != nil {
		return nil, err
	}

	hits := make([]Hit, len(docIDs))
	for i, d := range docIDs {
		hits[i] = Hit{DocID: d, Title: title[d], Source: source[d], Score: fused[d], Reliability: rel[d], Snippet: snippet[d]}
	}
	return hits, nil
}

// rankItem is one retriever's ranked candidate (already in rank order).
type rankItem struct {
	docID   string
	snippet string
	rowid   int64 // a BM25 item's row, to read its snippet once it is shown
}

// ranking is one retriever's candidates in rank order, and the weight of the
// RRF points they earn.
type ranking struct {
	items  []rankItem
	weight float64
	match  string // a BM25 ranking's MATCH expression, for its snippets
}

// rrfFuse combines ranked lists by weighted Reciprocal Rank Fusion (each hit
// earns weight / (RRFK + rank)) and keeps the first non-empty snippet seen per doc.
func rrfFuse(rankings ...ranking) (fused map[string]float64, snippet map[string]string) {
	fused = make(map[string]float64)
	snippet = make(map[string]string)
	for _, r := range rankings {
		for rank, it := range r.items {
			fused[it.docID] += r.weight / float64(RRFK+rank+1)
			if snippet[it.docID] == "" && it.snippet != "" {
				snippet[it.docID] = it.snippet
			}
		}
	}
	return fused, snippet
}

// sortByFusedScore orders docIDs by fused score, with reliability as tiebreak.
func sortByFusedScore(docIDs []string, fused, rel map[string]float64) {
	sort.Slice(docIDs, func(i, j int) bool {
		di, dj := docIDs[i], docIDs[j]
		switch {
		case fused[di] != fused[dj]:
			return fused[di] > fused[dj]
		case rel[di] != rel[dj]:
			return rel[di] > rel[dj]
		default:
			return di < dj
		}
	})
}

var ftsToken = regexp.MustCompile(`[\p{L}\p{N}_]+`)

// ftsQuery turns free text into a safe FTS5 MATCH expression: each word becomes
// a quoted term, joined implicitly (AND). Empty if there are no usable tokens.
func ftsQuery(q string) string { return ftsTerms(q, " ") }

// ftsAnyQuery is ftsQuery with the terms joined by OR: a document holding one
// of the words matches.
func ftsAnyQuery(q string) string { return ftsTerms(q, " OR ") }

func ftsTerms(q, join string) string {
	toks := ftsToken.FindAllString(q, -1)
	if len(toks) == 0 {
		return ""
	}
	for i, t := range toks {
		toks[i] = `"` + t + `"`
	}
	return strings.Join(toks, join)
}

// bm25Rank returns up to limit doc_ids ranked by FTS5 BM25 for an FTS5 MATCH
// expression. Their snippets are read later, for the hits shown only
// (bm25Snippets): computed in this query, they were made for every document
// holding the words, long scripts included, and cost most of its time.
func (s *Store) bm25Rank(ctx context.Context, match string, limit int, only map[string]bool) ([]rankItem, error) {
	if match == "" {
		return nil, nil
	}
	args := []any{match}
	filter := ""
	if len(only) > 0 {
		marks := make([]string, 0, len(only))
		for src := range only {
			marks = append(marks, "?")
			args = append(args, src)
		}
		filter = "AND d.source IN (" + strings.Join(marks, ",") + ")"
	}
	q := `
		SELECT d.rowid, d.doc_id
		FROM docs_fts
		JOIN documents d ON d.rowid = docs_fts.rowid
		WHERE docs_fts MATCH ? ` + filter + `
		ORDER BY bm25(docs_fts, 0.0, ?, ?, 1.0)
		LIMIT ?`
	args = append(args, titleWeight, titleWeight/2, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("bm25 search: %w", err)
	}
	defer rows.Close()

	var out []rankItem
	for rows.Next() {
		var it rankItem
		if err := rows.Scan(&it.rowid, &it.docID); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// bm25Snippets sets the BM25 snippet of each shown doc a BM25 ranking found,
// over whatever snippet the vector gave it, unless the BM25 one is empty.
func (s *Store) bm25Snippets(ctx context.Context, shown []string, snippet map[string]string, rankings []ranking) error {
	isShown := make(map[string]bool, len(shown))
	for _, d := range shown {
		isShown[d] = true
	}
	for _, r := range rankings {
		if r.match == "" {
			continue
		}
		docOf := map[int64]string{}
		args := []any{r.match}
		for _, it := range r.items {
			if isShown[it.docID] {
				docOf[it.rowid] = it.docID
				args = append(args, it.rowid)
			}
		}
		if len(docOf) == 0 {
			continue
		}
		rows, err := s.db.QueryContext(ctx, `
			SELECT rowid, snippet(docs_fts, 3, '', '', ' … ', 12)
			FROM docs_fts
			WHERE docs_fts MATCH ? AND rowid IN (`+strings.TrimSuffix(strings.Repeat("?,", len(docOf)), ",")+`)`, args...)
		if err != nil {
			return fmt.Errorf("bm25 snippets: %w", err)
		}
		for rows.Next() {
			var rowid int64
			var snip sql.NullString
			if err := rows.Scan(&rowid, &snip); err != nil {
				_ = rows.Close()
				return err
			}
			if snip.String != "" {
				snippet[docOf[rowid]] = snip.String
			}
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}
	return nil
}

// scoredDoc is a doc with its best vector score and that chunk's snippet.
type scoredDoc struct {
	docID   string
	score   float64
	snippet string
	chunk   int64 // rowid of the best chunk, whose text becomes the snippet
}

// vectorRank streams the embeddings table, scoring each chunk by cosine (dot,
// since vectors are L2-normalized) against qvec and keeping the best chunk per
// doc. Chunks whose dimension differs from qvec are skipped — so the tool
// degrades to BM25-only against a db embedded with a different model.
//
// The scan reads only each chunk's rowid, doc_id and vector, scored in place
// from the row's bytes: a full corpus is ~380k chunks, and copying each text
// and vector cost more than the scoring. The text of the winners alone is read
// afterwards, for their snippets.
func (s *Store) vectorRank(ctx context.Context, qvec []float32, limit int, only map[string]bool) ([]rankItem, error) {
	docs, err := s.vectorBest(ctx, qvec, only)
	if err != nil {
		return nil, err
	}
	return s.topItems(ctx, docs, limit)
}

// vectorRankSplit is vectorRank for two parts of the corpus in one pass over
// the vectors: the documents of the sources in code, and the others.
func (s *Store) vectorRankSplit(ctx context.Context, qvec []float32, limit int, code map[string]bool) (others, inCode []rankItem, err error) {
	docs, err := s.vectorBest(ctx, qvec, nil)
	if err != nil {
		return nil, nil, err
	}
	var a, b []scoredDoc
	for _, d := range docs {
		if code[sourceOf(d.docID)] {
			b = append(b, d)
		} else {
			a = append(a, d)
		}
	}
	if others, err = s.topItems(ctx, a, limit); err != nil {
		return nil, nil, err
	}
	if inCode, err = s.topItems(ctx, b, limit); err != nil {
		return nil, nil, err
	}
	return others, inCode, nil
}

// topItems keeps the limit best docs and reads their snippets.
func (s *Store) topItems(ctx context.Context, docs []scoredDoc, limit int) ([]rankItem, error) {
	top := topDocs(docs, limit)
	if err := s.chunkSnippets(ctx, top); err != nil {
		return nil, err
	}
	return rankItems(top), nil
}

// vectorBest scores every chunk and returns each document's best, unsorted.
func (s *Store) vectorBest(ctx context.Context, qvec []float32, only map[string]bool) ([]scoredDoc, error) {
	if len(qvec) == 0 {
		return nil, nil
	}
	if s.vecOn {
		if ix := s.vectorIndex(); ix != nil {
			return ix.best(qvec, only), nil
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT rowid, doc_id, embedding FROM embeddings`)
	if err != nil {
		return nil, nil // no embeddings table → vector disabled, not fatal
	}
	defer rows.Close()

	best := make(map[string]scoredDoc)
	for rows.Next() {
		var rowid int64
		var docID, blob sql.RawBytes // valid until the next Next: no copy per chunk
		if err := rows.Scan(&rowid, &docID, &blob); err != nil {
			return nil, err
		}
		if len(blob) != 4*len(qvec) {
			continue
		}
		if len(only) > 0 && !only[sourceOf(string(docID))] {
			continue
		}
		score := dotBytes(qvec, blob)
		if cur, ok := best[string(docID)]; !ok || score > cur.score { // a map lookup by string(bytes) doesn't allocate
			id := string(docID)
			best[id] = scoredDoc{docID: id, score: score, chunk: rowid}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	docs := make([]scoredDoc, 0, len(best))
	for _, d := range best {
		docs = append(docs, d)
	}
	return docs, nil
}

// chunkSnippets reads the best chunk's text of each doc and makes its snippet.
func (s *Store) chunkSnippets(ctx context.Context, docs []scoredDoc) error {
	if len(docs) == 0 {
		return nil
	}
	ids := make([]string, len(docs))
	args := make([]any, len(docs))
	at := make(map[int64]int, len(docs))
	for i, d := range docs {
		ids[i], args[i], at[d.chunk] = "?", d.chunk, i
	}
	rows, err := s.db.QueryContext(ctx, `SELECT rowid, chunk_text FROM embeddings WHERE rowid IN (`+strings.Join(ids, ",")+`)`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var rowid int64
		var text sql.NullString
		if err := rows.Scan(&rowid, &text); err != nil {
			return err
		}
		docs[at[rowid]].snippet = snippetOf(text.String)
	}
	return rows.Err()
}

// topDocs returns the limit best-scoring docs, best first.
func topDocs(docs []scoredDoc, limit int) []scoredDoc {
	sort.Slice(docs, func(i, j int) bool { return docs[i].score > docs[j].score })
	if limit > 0 && len(docs) > limit {
		docs = docs[:limit]
	}
	return docs
}

func rankItems(docs []scoredDoc) []rankItem {
	items := make([]rankItem, len(docs))
	for i, d := range docs {
		items[i] = rankItem{docID: d.docID, snippet: d.snippet}
	}
	return items
}

func dot(a, b []float32) float64 {
	var sum float64
	for i := range a {
		sum += float64(a[i]) * float64(b[i])
	}
	return sum
}

// dotBytes is dot(a, decodeVec(b)) computed from the bytes in place, with the
// same arithmetic, so the scores are identical to the bit.
func dotBytes(a []float32, b []byte) float64 {
	var sum float64
	for i := range a {
		sum += float64(a[i]) * float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:])))
	}
	return sum
}

func decodeVec(b []byte) []float32 {
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return v
}

func snippetOf(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 160 {
		s = s[:160] + " …"
	}
	return s
}

// meta fetches title/source/reliability for a set of doc_ids.
func (s *Store) meta(ctx context.Context, docIDs []string) (rel map[string]float64, title, source map[string]string, err error) {
	rel = make(map[string]float64)
	title = make(map[string]string)
	source = make(map[string]string)
	if len(docIDs) == 0 {
		return rel, title, source, nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(docIDs)), ",")
	args := make([]any, len(docIDs))
	for i, d := range docIDs {
		args[i] = d
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT doc_id, title, source, reliability FROM documents WHERE doc_id IN (`+ph+`)`, args...)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var d, t, src string
		var r float64
		if err := rows.Scan(&d, &t, &src, &r); err != nil {
			return nil, nil, nil, err
		}
		title[d], source[d], rel[d] = t, src, r
	}
	return rel, title, source, rows.Err()
}

// Get returns the full document for a doc_id, or (nil, nil) if absent.
func (s *Store) Get(ctx context.Context, docID string) (*Doc, error) {
	const q = `
		SELECT doc_id, source, title, summary, body, url, content_path,
		       themes, metadata, source_type, reliability
		FROM documents WHERE doc_id = ?`
	var d Doc
	var summary, url, contentPath, themes, metadata, sourceType sql.NullString
	err := s.db.QueryRowContext(ctx, q, docID).Scan(
		&d.DocID, &d.Source, &d.Title, &summary, &d.Body, &url, &contentPath,
		&themes, &metadata, &sourceType, &d.Reliability,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", docID, err)
	}
	d.Summary = summary.String
	d.URL = url.String
	d.ContentPath = contentPath.String
	d.Themes = themes.String
	d.Metadata = metadata.String
	d.SourceType = sourceType.String
	return &d, nil
}
