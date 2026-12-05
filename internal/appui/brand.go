package appui

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
)

// Both rasters derive from the same scalable master.
//go:generate resvg -w 1024 assets/lightbox.svg ../../icon.png
//go:generate resvg -w 256 assets/lightbox.svg assets/lightbox.png

//go:embed assets/lightbox.png
var lightboxPNG []byte

func BrandPNG() []byte { return bytes.Clone(lightboxPNG) }

var lightboxLogo = func() image.Image {
	img, err := png.Decode(bytes.NewReader(lightboxPNG))
	if err != nil {
		panic(err)
	}
	return img
}()
