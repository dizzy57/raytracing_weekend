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

func (v *Vec3) MulInplace(x float64) {
	v[0] *= x
	v[1] *= x
	v[2] *= x
}

func (v Vec3) Mul(x float64) Vec3 {
	v.MulInplace(x)
	return v
}

func (v *Vec3) DivInplace(x float64) {
	v[0] /= x
	v[1] /= x
	v[2] /= x
}

func UnitVector(v Vec3) Vec3 {
	v.DivInplace(v.Length())
	return v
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

func Dot(v, w Vec3) float64 {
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

//region Ray
type Ray struct {
	A Vec3
	B Vec3
}

func (r Ray) Origin() Vec3 {
	return r.A
}

func (r Ray) Direction() Vec3 {
	return r.B
}

func (r Ray) PointAtParameter(t float64) Vec3 {
	return r.A.Add(r.B.Mul(t))
}

//endregion

func HitSphere(center Vec3, radius float64, r Ray) float64 {
	oc := r.Origin().Sub(center)
	a := Dot(r.Direction(), r.Direction())
	b := 2 * Dot(oc, r.Direction())
	c := Dot(oc, oc) - radius*radius
	discriminant := b*b - 4*a*c
	if discriminant < 0 {
		return -1
	} else {
		return (-b - math.Sqrt(discriminant)) / (2 * a)
	}
}

func Color(r Ray) Vec3 {
	sphereCenter := Vec3{0, 0, -1}
	t := HitSphere(sphereCenter, 0.5, r)
	if t > 0 {
		n := UnitVector(r.PointAtParameter(t).Sub(sphereCenter))
		return n.Add(Vec3{1, 1, 1}).Mul(0.5)
	}

	unitDirection := UnitVector(r.Direction())
	t = 0.5 * (unitDirection.Y() + 1.0)
	white := Vec3{1, 1, 1}
	blue := Vec3{0.5, 0.7, 1}

	return white.Mul(1 - t).Add(blue.Mul(t))
}

func main() {
	const (
		nx = 200
		ny = 100
	)

	lowerLeftCorner := Vec3{-2, -1, -1}
	horizontal := Vec3{4, 0, 0}
	vertical := Vec3{0, 2, 0}
	origin := Vec3{0, 0, 0}

	img := image.NewRGBA(image.Rect(0, 0, nx, ny))

	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			u := float64(i) / nx
			v := float64(j) / ny
			r := Ray{origin, lowerLeftCorner.Add(horizontal.Mul(u)).Add(vertical.Mul(v))}
			col := Color(r)
			img.Set(i, ny-j-1, col.RGBAColor())
		}
	}

	f, _ := os.OpenFile("out.png", os.O_WRONLY|os.O_CREATE, 0600)
	defer f.Close()
	png.Encode(f, img)
}
