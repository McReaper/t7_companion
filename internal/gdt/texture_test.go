package gdt

import (
	"bytes"
	"compress/lzw"
	"compress/zlib"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testTIFF describes a 4x4 TIFF of two strips; its alpha is 200 everywhere,
// or 90 at the last pixel when it varies.
type testTIFF struct {
	bo                   byteOrder
	samples, bits        int
	compression          int
	predictor, planar    int
	varies               bool
	missingStrip, tagged bool // tagged: with the ExtraSamples tag
}

type byteOrder interface {
	binary.ByteOrder
	binary.AppendByteOrder
}

func (tt testTIFF) bytes(t *testing.T) []byte {
	t.Helper()
	const side = 4
	size := tt.bits / 8
	sample := func(b []byte, v int) []byte {
		if size == 1 {
			return append(b, byte(v))
		}
		return tt.bo.AppendUint16(b, uint16(v))
	}
	alpha := 3 // after the colors, or after the gray
	if tt.samples == 2 {
		alpha = 1
	}
	var strips [][]byte
	for s := range 2 {
		var raw []byte
		for y := s * 2; y < s*2+2; y++ {
			prev := make([]int, tt.samples)
			for x := range side {
				for c := range tt.samples {
					v := 200
					if c < alpha {
						v = (x*31 + y*17 + c*5) % 256 // the color varies: only the alpha counts
					} else if c == alpha && tt.varies && x == side-1 && y == side-1 {
						v = 90
					}
					if size == 2 {
						v *= 257
					}
					if tt.predictor == 2 {
						v, prev[c] = v-prev[c], v
					}
					raw = sample(raw, v)
				}
			}
		}
		var b bytes.Buffer
		switch tt.compression {
		case 8:
			z := zlib.NewWriter(&b)
			_, _ = z.Write(raw)
			_ = z.Close()
		case 5: // a strip this short never reaches the code widths TIFF's LZW differs on
			z := lzw.NewWriter(&b, lzw.MSB, 8)
			_, _ = z.Write(raw)
			_ = z.Close()
		default:
			b.Write(raw)
		}
		strips = append(strips, b.Bytes())
	}
	if tt.missingStrip {
		strips = strips[:1]
	}
	magic := []byte("II*\x00")
	if tt.bo == byteOrder(binary.BigEndian) {
		magic = []byte("MM\x00*")
	}
	out := append(magic, 0, 0, 0, 0)
	var offs, sizes []int
	for _, s := range strips {
		offs, sizes = append(offs, len(out)), append(sizes, len(s))
		out = append(out, s...)
	}
	array := func(vals []int) int { // the value of a LONG tag: itself, or where its values are
		if len(vals) == 1 {
			return vals[0]
		}
		at := len(out)
		for _, v := range vals {
			out = tt.bo.AppendUint32(out, uint32(v))
		}
		return at
	}
	bits := make([]int, max(tt.samples, 1))
	for i := range bits {
		bits[i] = tt.bits
	}
	tags := [][3]int{{256, 1, side}, {257, 1, side}, {258, len(bits), array(bits)}, {259, 1, tt.compression},
		{273, len(offs), array(offs)}, {277, 1, tt.samples}, {278, 1, 2}, {279, len(sizes), array(sizes)}, {284, 1, tt.planar}, {317, 1, tt.predictor}}
	if tt.tagged {
		tags = append(tags, [3]int{338, 1, 2})
	}
	tt.bo.PutUint32(out[4:], uint32(len(out)))
	out = tt.bo.AppendUint16(out, uint16(len(tags)))
	for _, e := range tags {
		out = tt.bo.AppendUint16(out, uint16(e[0]))
		out = tt.bo.AppendUint16(out, 4)
		out = tt.bo.AppendUint32(out, uint32(e[1]))
		out = tt.bo.AppendUint32(out, uint32(e[2]))
	}
	return append(out, 0, 0, 0, 0)
}

func TestAlphaVariesInTIFF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.tif")
	varies := func(tt testTIFF) (bool, error) {
		t.Helper()
		if err := os.WriteFile(path, tt.bytes(t), 0o644); err != nil {
			t.Fatal(err)
		}
		return alphaVaries(path)
	}
	for _, bo := range []byteOrder{binary.LittleEndian, binary.BigEndian} {
		for _, bits := range []int{8, 16} {
			for _, compression := range []int{1, 5, 8} {
				for _, predictor := range []int{1, 2} {
					for _, want := range []bool{false, true} {
						tt := testTIFF{bo: bo, samples: 4, bits: bits, compression: compression, predictor: predictor, planar: 1, varies: want}
						if got, err := varies(tt); err != nil || got != want {
							t.Errorf("%+v: %v %v", tt, got, err)
						}
						tt.samples = 2 // gray and alpha
						if got, err := varies(tt); err != nil || got != want {
							t.Errorf("%+v: %v %v", tt, got, err)
						}
						tt.tagged, tt.samples = true, 5 // the alpha is the fourth sample, whatever follows it
						if got, err := varies(tt); err != nil || got != want {
							t.Errorf("%+v: %v %v", tt, got, err)
						}
					}
				}
			}
		}
	}
	for _, samples := range []int{1, 3} {
		opaque := testTIFF{bo: binary.LittleEndian, samples: samples, bits: 8, compression: 1, predictor: 1, planar: 1}
		if got, err := varies(opaque); err != nil || got {
			t.Errorf("%d channels, no alpha: %v %v", samples, got, err)
		}
	}
	eight := testTIFF{bo: binary.LittleEndian, samples: 8, bits: 8, compression: 1, predictor: 1, planar: 1, varies: true}
	if got, err := varies(eight); err != nil || !got {
		t.Errorf("eight channels: %v %v", got, err)
	}
	for name, tt := range map[string]testTIFF{
		"no channel":          {bo: binary.LittleEndian, samples: 0, bits: 8, compression: 1, predictor: 1, planar: 1},
		"nine channels":       {bo: binary.LittleEndian, samples: 9, bits: 8, compression: 1, predictor: 1, planar: 1},
		"planar":              {bo: binary.LittleEndian, samples: 4, bits: 8, compression: 1, predictor: 1, planar: 2},
		"unknown compression": {bo: binary.LittleEndian, samples: 4, bits: 8, compression: 7, predictor: 1, planar: 1},
		"a strip missing":     {bo: binary.LittleEndian, samples: 4, bits: 8, compression: 1, predictor: 1, planar: 1, missingStrip: true},
	} {
		if got, err := varies(tt); err == nil || got {
			t.Errorf("%s: %v, want an error", name, got)
		}
	}
}

func TestAStockFieldsValueIsTheMostCommonTheSmallestOfATie(t *testing.T) {
	for range 20 { // a map's order changes
		if v, n := mostCommon(map[string]int{"b": 2, "a": 2, "c": 2, "d": 1}); v != "a" || n != 7 {
			t.Fatalf("%q of %d", v, n)
		}
		if v, n := mostCommon(map[string]int{"a": 1, "z": 3}); v != "z" || n != 4 {
			t.Fatalf("%q of %d", v, n)
		}
	}
}

func TestAlphaVariesInPNG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.png")
	nrgba := func(last uint8) image.Image {
		m := image.NewNRGBA(image.Rect(0, 0, 4, 4))
		for i := range 16 {
			m.SetNRGBA(i%4, i/4, color.NRGBA{uint8(i), 0, 0, 200})
		}
		m.SetNRGBA(3, 3, color.NRGBA{0, 0, 0, last})
		return m
	}
	paletted := image.NewPaletted(image.Rect(0, 0, 2, 1), color.Palette{color.NRGBA{1, 1, 1, 255}, color.NRGBA{A: 0}})
	paletted.SetColorIndex(1, 0, 1)
	for name, tc := range map[string]struct {
		img  image.Image
		want bool
	}{
		"gray":        {image.NewGray(image.Rect(0, 0, 4, 4)), false},
		"uniform":     {nrgba(200), false},
		"one pixel":   {nrgba(199), true},
		"palette":     {paletted, true},
		"single tone": {image.NewPaletted(image.Rect(0, 0, 2, 1), paletted.Palette), false},
	} {
		var b bytes.Buffer
		if err := png.Encode(&b, tc.img); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := alphaVaries(path); err != nil || got != tc.want {
			t.Errorf("%s: %v %v, want %v", name, got, err, tc.want)
		}
	}
	if err := os.WriteFile(path, []byte("DDS |not a texture we read"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := alphaVaries(path); err == nil {
		t.Error("an unknown format can't be told")
	}
}

// An image made for a texture whose alpha varies keeps it: most stock color
// maps are opaque, so their most common compression drops it, and with it a
// decal's shape.
func TestImageKeepsAnAlphaThatVaries(t *testing.T) {
	w := fixture(t)
	put(t, w, "stock.gdtdef", []byte("source_data/stock_img.gdt\n"))
	put(t, w, "deffiles/image.awi", []byte("\tAsset.AddEntry_Combo( \"semantic\", \"diffuseMap | normalMap\" );\n\tAsset.AddEntry_Combo( \"compressionMethod\", compressionMethodStr );\n"))
	var g strings.Builder
	g.WriteString("{\r\n")
	for i, method := range []string{noAlpha, noAlpha, noAlpha, noAlpha, "compressed low color", "compressed high color", "compressed high color"} {
		g.WriteString("\t\"s" + string(rune('0'+i)) + "\" ( \"image.gdf\" )\r\n\t{\r\n\t\t\"compressionMethod\" \"" + method + "\"\r\n\t\t\"semantic\" \"diffuseMap\"\r\n\t}\r\n")
	}
	g.WriteString("}\r\n")
	put(t, w, "source_data/stock_img.gdt", []byte(g.String()))
	tif := testTIFF{bo: binary.LittleEndian, samples: 4, bits: 8, compression: 1, predictor: 1, planar: 1}
	put(t, w, "texture_assets/opaque.tif", tif.bytes(t))
	tif.varies = true
	put(t, w, "texture_assets/shape.tif", tif.bytes(t))
	put(t, w, "texture_assets/unknown.dds", []byte("DDS |not a texture we read"))
	put(t, w, "share/raw/techsetdefs_stable/geometry/lit_decal_x.techsetdef", []byte("#include \"color_base\"\n"))
	w, err := Open(w.Root) // sees the techset just added
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		texture, materialType string
		set                   map[string]string
		method, note, warning string
	}{
		{"shape.tif", "lit_decal_x", nil, "compressed high color", "the texture's alpha varies: compressionMethod \"compressed high color\", which keeps it", ""},
		{"shape.tif", "lit", nil, "compressed high color", "alpha varies", ""}, // kept whatever reads it: a kept alpha only costs memory
		{"opaque.tif", "lit_decal_x", nil, noAlpha, "most common value", ""},
		{"unknown.dds", "lit_decal_x", nil, noAlpha, "most common value", `set compressionMethod (stock images that keep it mostly use "compressed high color")`},
		{"unknown.dds", "lit", nil, noAlpha, "most common value", ""},
		{"shape.tif", "lit_decal_x", map[string]string{"compressionMethod": noAlpha}, noAlpha, "most common value", ""}, // the request wins
		{"unknown.dds", "lit_decal_x", map[string]string{"compressionMethod": "uncompressed"}, "uncompressed", "most common value", ""},
	} {
		name := tc.texture + " for " + tc.materialType
		r, err := w.Edit(EditRequest{File: "source_data/a.gdt", Asset: "new", Set: tc.set,
			Image: &ImageSpec{Texture: "texture_assets/" + tc.texture, MaterialType: tc.materialType, Field: "colorMap"}})
		if err != nil || !r.Written {
			t.Fatalf("%s: %+v %v", name, r, err)
		}
		f, err := ParseFile(filepath.Join(w.Root, "source_data", "a.gdt"))
		if err != nil {
			t.Fatal(err)
		}
		if v, _ := f.Find("new").Get("compressionMethod"); v != tc.method {
			t.Errorf("%s: compressionMethod %q, want %q", name, v, tc.method)
		}
		if !strings.Contains(strings.Join(r.Changes, "\n"), tc.note) {
			t.Errorf("%s: %q lacks %q", name, r.Changes, tc.note)
		}
		warned := ""
		for _, is := range r.Issues {
			warned += is.Msg
		}
		if (tc.warning == "") != (warned == "") || !strings.Contains(warned, tc.warning) {
			t.Errorf("%s: warned %q, want %q", name, warned, tc.warning)
		}
		if err := os.Remove(filepath.Join(w.Root, "source_data", "a.gdt")); err != nil {
			t.Fatal(err)
		}
		w.Touched(filepath.Join(w.Root, "source_data", "a.gdt"))
	}
}

// FuzzTIFF feeds the TIFF reader arbitrary files: it must neither panic nor
// hang, whatever the tags claim.
func FuzzTIFF(f *testing.F) {
	for _, tt := range []testTIFF{
		{bo: binary.LittleEndian, samples: 4, bits: 8, compression: 1, predictor: 1, planar: 1, varies: true},
		{bo: binary.BigEndian, samples: 5, bits: 16, compression: 5, predictor: 1, planar: 1},
		{bo: binary.LittleEndian, samples: 4, bits: 8, compression: 8, predictor: 2, planar: 1},
	} {
		f.Add(tt.bytes(&testing.T{}))
	}
	// no channel, so rows of no byte, and 808 million of them to read
	f.Add([]byte("MM00\x00\x00\x00\xb6000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\x00\x00\x00\x1000000000000000000000000000000000\x00\n\x01\x00\x00\x04\x00\x00\x000\x00\x00\x00\x04\x01\x01\x00\x04\x00\x00\x000\x00\x00\x000\x01\x02\x00\x04\x00\x00\x00 \x00\x00\x00\x92\x01\x03\x00\x04\x00\x00\x00\x01\x00\x00\x00\x05\x01\x11\x00\x04\x00\x00\x00\x02\x00\x00\x000\x01\x15\x00\x04\x00\x00\x00\x01\x00\x00\x00\x00\x00\x050000000000\x01\x17\x00\x04\x00\x00\x00\x02\x00\x00\x000000000000000000000000000"))
	f.Fuzz(func(_ *testing.T, src []byte) {
		if t, err := readTIFF(bytes.NewReader(src)); err == nil {
			_, _ = t.alphaVaries()
		}
	})
}
