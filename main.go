package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

//region Vec3
type Vec3 [3]float64

func (v Vec3) X() float64 {
	return v[0]
}

func (v Vec3) Y() float64 {
	return v[1]
}

func (v Vec3) Z() float64 {
	return v[2]
}

func (v Vec3) LengthSquared() float64 {
	return v[0]*v[0] + v[1]*v[1] + v[2]*v[2]
}

func (v Vec3) Length() float64 {
	return math.Sqrt(v.LengthSquared())
}

func (v *Vec3) MulScalarInplace(x float64) {
	v[0] *= x
	v[1] *= x
	v[2] *= x
}

func (v *Vec3) DivScalarInplace(x float64) {
	v[0] /= x
	v[1] /= x
	v[2] /= x
}

func (v *Vec3) MakeUnitVector(x float64) {
	v.DivScalarInplace(v.Length())
}

func (v Vec3) Add(w Vec3) Vec3 {
	return Vec3{
		v[0] + w[0],
		v[1] + w[1],
		v[2] + w[2],
	}
}

func (v Vec3) Sub(w Vec3) Vec3 {
	return Vec3{
		v[0] - w[0],
		v[1] - w[1],
		v[2] - w[2],
	}
}

func (v Vec3) Dot(w Vec3) float64 {
	return v[0]*w[0] + v[1]*w[1] + v[2]*w[2]
}

func (v Vec3) Cross(w Vec3) Vec3 {
	return Vec3{
		v[1]*w[2] - v[2]*w[1],
		-(v[0]*w[2] - v[2]*w[0]),
		v[0]*w[1] - v[1]*w[0],
	}
}

func (v Vec3) RGBAColor() color.RGBA {
	ir := uint8(v[0] * 255.99)
	ig := uint8(v[1] * 255.99)
	ib := uint8(v[2] * 255.99)

	return color.RGBA{ir, ig, ib, 255}
}

//endregion

func main() {
	const (
		nx = 200
		ny = 100
	)

	img := image.NewRGBA(image.Rect(0, 0, nx, ny))

	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			col := Vec3{float64(i) / nx, float64(j) / ny, 0.2}

			img.Set(i, ny-j-1, col.RGBAColor())
		}
	}

	f, _ := os.OpenFile("out.png", os.O_WRONLY|os.O_CREATE, 0600)
	defer f.Close()
	png.Encode(f, img)
}
