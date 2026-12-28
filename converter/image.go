package converter

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
)

const (
	// The screen of the Xteink X3, in pixels.
	screenWidth  = 528
	screenHeight = 792

	// Larger images are dropped, to keep decoding affordable on small hardware.
	maxImagePixels = 16 << 20
)

// fitImage shrinks an image to fit the screen and re-encodes it as baseline
// JPEG or PNG; CrossPoint may not show progressive JPEGs. It returns nil if the
// image cannot be decoded or is too large to decode safely.
func fitImage(data []byte) []byte {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > maxImagePixels/config.Height {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}

	w, h := config.Width, config.Height
	if w > screenWidth {
		w, h = screenWidth, max(1, h*screenWidth/w)
	}
	if h > screenHeight {
		w, h = max(1, w*screenHeight/h), screenHeight
	}
	if w != config.Width || h != config.Height {
		img = shrink(img, w, h)
	}

	// Grayscale images stay single channel.
	if config.ColorModel == color.GrayModel {
		gray := image.NewGray(image.Rect(0, 0, w, h))
		draw.Draw(gray, gray.Bounds(), img, img.Bounds().Min, draw.Src)
		img = gray
	}

	var buf bytes.Buffer
	if format == "jpeg" {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		return nil
	}
	return buf.Bytes()
}

// shrink scales src down to w by h, averaging the pixels that fall into each
// destination pixel.
func shrink(src image.Image, w, h int) image.Image {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+(y+1)*b.Dy()/h
		for x := range w {
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+(x+1)*b.Dx()/w
			var sum [4]uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					r, g, bl, a := src.At(sx, sy).RGBA()
					sum[0] += uint64(r)
					sum[1] += uint64(g)
					sum[2] += uint64(bl)
					sum[3] += uint64(a)
				}
			}
			n := uint64((x1 - x0) * (y1 - y0))
			dst.SetRGBA(x, y, color.RGBA{
				uint8(sum[0] / n >> 8), uint8(sum[1] / n >> 8),
				uint8(sum[2] / n >> 8), uint8(sum[3] / n >> 8),
			})
		}
	}
	return dst
}
