package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	const (
		nx = 200
		ny = 100
	)

	img := image.NewRGBA(image.Rect(0, 0, nx, ny))

	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			r := float64(i) / nx
			g := float64(j) / ny
			b := 0.2

			ir := uint8(255.99 * r)
			ig := uint8(255.99 * g)
			ib := uint8(255.99 * b)
			img.Set(i, ny-j-1, color.RGBA{ir, ig, ib, 255})
		}
	}

	f, _ := os.OpenFile("out.png", os.O_WRONLY|os.O_CREATE, 0600)
	defer f.Close()
	png.Encode(f, img)
}
