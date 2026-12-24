package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/McReaper/t7_companion/internal/embed"
	"github.com/McReaper/t7_companion/internal/store"
)

// defaultResults is how many documents a search returns unless asked.
const defaultResults = 10

func newSearchCmd() *cobra.Command {
	var (
		num     int
		bm25    bool
		vector  bool
		scores  bool
		sources []string
	)
	cmd := &cobra.Command{
		Use:   "search <query>...",
		Short: "Hybrid (BM25 + vector) search",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if bm25 && vector {
				return fmt.Errorf("--bm25 and --vector each keep one half of the search: pass one, or neither for both")
			}
			return runSearch(cmd, strings.Join(args, " "), num, bm25, vector, scores, sources)
		},
	}
	cmd.Flags().IntVarP(&num, "num", "n", defaultResults, "number of results")
	cmd.Flags().BoolVar(&bm25, "bm25", false, "keyword-only (skip vector embedding)")
	cmd.Flags().BoolVar(&vector, "vector", false, "semantic-only (skip the keyword index): with --bm25, compares what each half finds")
	cmd.Flags().BoolVar(&scores, "scores", false, "show fused RRF score + reliability per hit")
	cmd.Flags().StringSliceVar(&sources, "source", nil, "only these sources: a group ("+strings.Join(store.SourceGroups(), ", ")+") or a source name; comma-separated or repeated")
	return cmd
}

func runSearch(cmd *cobra.Command, query string, num int, bm25, vector, scores bool, sources []string) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	defer st.Close()
	only, err := st.ResolveSources(cmd.Context(), sources)
	if err != nil {
		return err
	}

	var qvec []float32
	if !bm25 {
		if qvec, err = embedQuery(query); err != nil {
			return err
		}
	}

	keywords := query
	if vector {
		keywords = "" // an empty keyword query leaves the ranking to the vectors
	}
	hits, err := st.Search(cmd.Context(), keywords, qvec, num, only...)
	if err != nil {
		return err
	}
	if len(hits) == 0 {
		// a question's every word is in no one document: rank those holding some
		if hits, err = st.SearchAnyWord(cmd.Context(), keywords, num, only...); err != nil {
			return err
		}
		if len(hits) > 0 {
			fmt.Fprintln(cmd.ErrOrStderr(), "no document holds every word: these hold some of them (fewer words search better)")
		}
	}
	if len(hits) == 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), "no results")
		return nil
	}
	printHits(cmd.OutOrStdout(), hits, scores)
	return nil
}

func embedQuery(query string) ([]float32, error) {
	emb, err := embed.New()
	if err != nil {
		return nil, err
	}
	return emb.Embed(query)
}

func printHits(out io.Writer, hits []store.Hit, showScores bool) {
	for i, h := range hits {
		if head := partHeading(hits, i); head != "" {
			fmt.Fprintln(out, head)
		}
		if showScores {
			fmt.Fprintf(out, "%2d. [rrf %.4f · rel %.2f] %s  (%s)\n", i+1, h.Score, h.Reliability, h.DocID, h.Source)
		} else {
			fmt.Fprintf(out, "%2d. %s  (%s)\n", i+1, h.DocID, h.Source)
		}
		fmt.Fprintf(out, "    %s\n", h.Title)
		if h.Snippet != "" {
			fmt.Fprintf(out, "    %s\n", h.Snippet)
		}
	}
}

// partHeading is the line printed before hit i of a search that lists pages
// then code files (store.Search, unfiltered): one heading before the pages and
// one before the code, when both are listed. Otherwise none.
func partHeading(hits []store.Hit, i int) string {
	if len(hits) == 0 || hits[0].Code || !hits[len(hits)-1].Code {
		return ""
	}
	switch {
	case i == 0:
		return "Guides, threads and docs:"
	case hits[i].Code && !hits[i-1].Code:
		return "Code and data files (scripts, mod-tools files, entity and asset definitions):"
	}
	return ""
}
