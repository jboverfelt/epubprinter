package converter

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"testing"
)

func TestFitImage(t *testing.T) {
	encoders := map[string]func(io.Writer, image.Image) error{
		"png":  png.Encode,
		"jpeg": func(w io.Writer, m image.Image) error { return jpeg.Encode(w, m, nil) },
	}
	for format, encode := range encoders {
		for _, c := range []struct{ w, h, wantW, wantH int }{
			{2000, 1000, 528, 264},
			{500, 2000, 198, 792},
			{100, 50, 100, 50},
		} {
			var buf bytes.Buffer
			if err := encode(&buf, image.NewGray(image.Rect(0, 0, c.w, c.h))); err != nil {
				t.Fatal(err)
			}
			got, gotFormat, err := image.DecodeConfig(bytes.NewReader(fitImage(buf.Bytes())))
			if err != nil {
				t.Fatal(err)
			}
			if got.Width != c.wantW || got.Height != c.wantH || gotFormat != format {
				t.Errorf("%s %dx%d: got %s %dx%d", format, c.w, c.h, gotFormat, got.Width, got.Height)
			}
		}
	}
	if fitImage([]byte("not an image")) != nil {
		t.Error("expected nil for undecodable data")
	}
}
