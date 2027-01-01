package picture

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func plain(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill(img, img.Rect, c)
	return img
}

func TestSheetLaysItsPicturesOutInOrder(t *testing.T) {
	red, green, blue := color.RGBA{200, 0, 0, 255}, color.RGBA{0, 200, 0, 255}, color.RGBA{0, 0, 200, 255}
	s := Sheet([]Tile{{plain(100, 60, red), "1 0.00s"}, {plain(100, 60, green), "2 0.50s"}, {plain(100, 60, blue), "3 1.00s"}}, 1000)
	if s.Rect.Dx() != 204 || s.Rect.Dy() != 124 {
		t.Fatalf("two by two, at their own size: %v", s.Rect)
	}
	for _, c := range []struct {
		x, y int
		want color.RGBA
	}{{90, 50, red}, {194, 50, green}, {90, 114, blue}, {194, 114, plate}} {
		if got := s.RGBAAt(c.x, c.y); got != c.want {
			t.Errorf("at %d,%d: %v, want %v", c.x, c.y, got, c.want)
		}
	}
	if s = Sheet([]Tile{{plain(400, 200, red), "1"}}, 100); s.Rect.Dx() != 100 || s.Rect.Dy() != 50 {
		t.Errorf("scaled down to the sheet: %v", s.Rect)
	}
	if s = Sheet(nil, 100); !s.Rect.Empty() {
		t.Errorf("nothing to lay: %v", s.Rect)
	}
}

func TestJPEG(t *testing.T) {
	b, err := JPEG(plain(20, 10, color.RGBA{200, 0, 0, 255}))
	if err != nil {
		t.Fatal(err)
	}
	if img, err := jpeg.Decode(bytes.NewReader(b)); err != nil || img.Bounds().Dx() != 20 {
		t.Errorf("read back: %v", err)
	}
	if _, err := JPEG(image.NewRGBA(image.Rect(0, 0, 70000, 1))); err == nil {
		t.Error("a picture too wide for a JPEG")
	}
}
