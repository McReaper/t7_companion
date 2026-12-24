package gdt

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"

	"golang.org/x/image/tiff/lzw"
)

// What gdt_edit reads of a texture file: its size and whether its alpha
// carries something. PNG goes through the standard library. TIFF is read here:
// golang.org/x/image/tiff refuses a fourth channel no ExtraSamples tag
// explains, which is how most of an install's four-channel textures are saved.

// errTexture is a texture this package can't decode: nothing to check then.
var errTexture = fmt.Errorf("unsupported image format")

// imageSize reads a texture's dimensions.
func imageSize(path string) (int, int, error) {
	fh, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer fh.Close()
	if isPNG(fh) {
		cfg, err := png.DecodeConfig(fh)
		return cfg.Width, cfg.Height, err
	}
	t, err := readTIFF(fh)
	if err != nil {
		return 0, 0, err
	}
	wd, ht := t.first(tagWidth, 0), t.first(tagHeight, 0)
	if wd == 0 || ht == 0 {
		return 0, 0, fmt.Errorf("no dimensions in TIFF header")
	}
	return wd, ht, nil
}

// alphaVaries reports whether a texture has an alpha that isn't the same
// everywhere. An error means it can't tell.
func alphaVaries(path string) (bool, error) {
	fh, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer fh.Close()
	if !isPNG(fh) {
		t, err := readTIFF(fh)
		if err != nil {
			return false, err
		}
		return t.alphaVaries()
	}
	cfg, err := png.DecodeConfig(fh)
	if err != nil {
		return false, err
	}
	switch cfg.ColorModel {
	case color.RGBAModel, color.RGBA64Model, color.GrayModel, color.Gray16Model: // no alpha: spare the decoding
		return false, nil
	}
	if _, err := fh.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	img, err := png.Decode(fh)
	if err != nil {
		return false, err
	}
	return imageAlphaVaries(img), nil
}

func imageAlphaVaries(img image.Image) bool {
	b := img.Bounds()
	_, _, _, first := img.At(b.Min.X, b.Min.Y).RGBA()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != first {
				return true
			}
		}
	}
	return false
}

// isPNG reads the file's first bytes, and leaves it at its start.
func isPNG(fh *os.File) bool {
	head := make([]byte, 4)
	_, err := fh.ReadAt(head, 0)
	return err == nil && string(head) == "\x89PNG"
}

// The TIFF tags read here.
const (
	tagWidth        = 256
	tagHeight       = 257
	tagBits         = 258
	tagCompression  = 259
	tagStripOffsets = 273
	tagSamples      = 277
	tagRowsPerStrip = 278
	tagStripBytes   = 279
	tagPlanar       = 284
	tagPredictor    = 317
)

// maxTIFFValues bounds a tag's values, and the pixels of a row: more than any
// texture has, and a corrupt count must not allocate gigabytes.
const maxTIFFValues = 1 << 16

// tiffFile is a TIFF's first image: its tags, still in the file's byte order.
type tiffFile struct {
	r    io.ReaderAt
	bo   binary.ByteOrder
	tags map[uint16][]int
}

// readTIFF reads the tags of the first image that hold SHORT or LONG values.
func readTIFF(r io.ReaderAt) (*tiffFile, error) {
	head := make([]byte, 8)
	if _, err := r.ReadAt(head, 0); err != nil {
		return nil, err
	}
	t := &tiffFile{r: r, tags: map[uint16][]int{}}
	switch string(head[:2]) {
	case "II":
		t.bo = binary.LittleEndian
	case "MM":
		t.bo = binary.BigEndian
	default:
		return nil, errTexture
	}
	ifd := int64(t.bo.Uint32(head[4:]))
	cnt := make([]byte, 2)
	if _, err := r.ReadAt(cnt, ifd); err != nil {
		return nil, err
	}
	ents := make([]byte, 12*int(t.bo.Uint16(cnt)))
	if _, err := r.ReadAt(ents, ifd+2); err != nil {
		return nil, err
	}
	for ; len(ents) > 0; ents = ents[12:] {
		vals, err := t.values(ents[:12])
		if err != nil {
			return nil, err
		}
		t.tags[t.bo.Uint16(ents)] = vals
	}
	return t, nil
}

// values are a tag's, from its 12-byte entry: held in it when they fit in 4
// bytes, else at the offset it gives. Nil for a type other than SHORT and LONG.
func (t *tiffFile) values(entry []byte) ([]int, error) {
	size := map[uint16]int{3: 2, 4: 4}[t.bo.Uint16(entry[2:])]
	n := int64(t.bo.Uint32(entry[4:]))
	if size == 0 || n > maxTIFFValues {
		return nil, nil
	}
	raw := entry[8:12]
	if int(n)*size > len(raw) {
		raw = make([]byte, int(n)*size)
		if _, err := t.r.ReadAt(raw, int64(t.bo.Uint32(entry[8:]))); err != nil {
			return nil, err
		}
	}
	out := make([]int, n)
	for i := range out {
		if size == 2 {
			out[i] = int(t.bo.Uint16(raw[i*2:]))
		} else {
			out[i] = int(t.bo.Uint32(raw[i*4:]))
		}
	}
	return out, nil
}

// first is a tag's first value, or its default when the file doesn't set it.
func (t *tiffFile) first(tag uint16, def int) int {
	if v := t.tags[tag]; len(v) > 0 {
		return v[0]
	}
	return def
}

// alphaVaries looks at the alpha of each pixel, strip by strip, and stops at
// the first that differs: the sample after the three colors, or after the gray.
func (t *tiffFile) alphaVaries() (bool, error) {
	samples := t.first(tagSamples, 1)
	at := alphaSample(samples)
	if at < 0 {
		return false, nil
	}
	bits, wd, ht := t.first(tagBits, 1), t.first(tagWidth, 0), t.first(tagHeight, 0)
	if (bits != 8 && bits != 16) || samples < 1 || samples > 8 || wd <= 0 || wd > maxTIFFValues || ht <= 0 {
		return false, errTexture
	}
	offs, sizes, err := t.strips()
	if err != nil {
		return false, err
	}
	size := bits / 8
	pixel := size * samples
	var alpha []byte // the first pixel's
	row := make([]byte, wd*pixel)
	left := ht
	for i := range offs {
		strip, err := t.strip(offs[i], sizes[i])
		if err != nil {
			return false, err
		}
		for n := min(left, t.first(tagRowsPerStrip, ht)); n > 0; n-- {
			if _, err := io.ReadFull(strip, row); err != nil {
				return false, err
			}
			left--
			if t.first(tagPredictor, 1) == 2 {
				t.undoPredictor(row, at*size, pixel, size)
			}
			for p := at * size; p < len(row); p += pixel {
				if alpha == nil {
					alpha = bytes.Clone(row[p : p+size])
				}
				if !bytes.Equal(row[p:p+size], alpha) {
					return true, nil
				}
			}
		}
	}
	if left > 0 {
		return false, errTexture // strips missing
	}
	return false, nil
}

// strips are where the image's strips are, and their sizes.
func (t *tiffFile) strips() (offs, sizes []int, err error) {
	offs, sizes = t.tags[tagStripOffsets], t.tags[tagStripBytes]
	if t.first(tagPlanar, 1) != 1 || len(offs) == 0 || len(offs) != len(sizes) {
		return nil, nil, errTexture // tiled, planar or packed: no texture of an install is
	}
	return offs, sizes, nil
}

// alphaSample is which of a pixel's samples is its alpha, -1 for none.
func alphaSample(samples int) int {
	switch samples {
	case 1, 3:
		return -1
	case 2:
		return 1
	}
	return 3
}

// strip reads one strip's samples, uncompressed.
func (t *tiffFile) strip(off, size int) (io.Reader, error) {
	raw := io.NewSectionReader(t.r, int64(off), int64(size))
	switch t.first(tagCompression, 1) {
	case 1:
		return raw, nil
	case 5:
		return lzw.NewReader(raw, lzw.MSB, 8), nil
	case 8, 32946:
		return zlib.NewReader(raw)
	}
	return nil, errTexture
}

// undoPredictor turns a row of differences from the pixel before back into
// samples (horizontal differencing), alpha alone: nothing else is read.
func (t *tiffFile) undoPredictor(row []byte, alpha, pixel, size int) {
	for p := alpha + pixel; p < len(row); p += pixel {
		if size == 1 {
			row[p] += row[p-pixel]
		} else {
			t.bo.PutUint16(row[p:], t.bo.Uint16(row[p:])+t.bo.Uint16(row[p-pixel:]))
		}
	}
}
