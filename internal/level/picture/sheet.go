package picture

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
)

// Tile is a picture of a sheet and what is written in its corner: digits,
// "s", "." and spaces.
type Tile struct {
	Image   *image.RGBA
	Caption string
}

// sheetGap is the black line between two tiles.
const sheetGap = 4

// Sheet lays pictures of one size on one image, left to right then down, its
// longer side at most max, each with its caption in its upper left corner. One
// picture is no larger than it was taken.
func Sheet(tiles []Tile, max int) *image.RGBA {
	if len(tiles) == 0 {
		return image.NewRGBA(image.Rectangle{})
	}
	cols := int(math.Ceil(math.Sqrt(float64(len(tiles)))))
	rows := (len(tiles) + cols - 1) / cols
	w, h := tiles[0].Image.Rect.Dx(), tiles[0].Image.Rect.Dy()
	scale := math.Min(1, math.Min(
		float64(max-(cols-1)*sheetGap)/float64(cols*w),
		float64(max-(rows-1)*sheetGap)/float64(rows*h)))
	w, h = int(math.Max(1, float64(w)*scale)), int(math.Max(1, float64(h)*scale))
	sheet := image.NewRGBA(image.Rect(0, 0, cols*w+(cols-1)*sheetGap, rows*h+(rows-1)*sheetGap))
	fill(sheet, sheet.Rect, plate)
	for i, t := range tiles {
		at := image.Pt(i%cols*(w+sheetGap), i/cols*(h+sheetGap))
		small := Shrink(t.Image, w, h)
		for y := range small.Rect.Dy() {
			copy(sheet.Pix[sheet.PixOffset(at.X, at.Y+y):], small.Pix[y*small.Stride:][:small.Rect.Dx()*4])
		}
		writeText(sheet, at.X+4, at.Y+4, t.Caption)
	}
	return sheet
}

// JPEG encodes a picture of the game, which as a PNG weighs megabytes.
func JPEG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
