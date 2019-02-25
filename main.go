package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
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

func (v Vec3) Div(x float64) Vec3 {
	v.DivInplace(x)
	return v
}

func UnitVector(v Vec3) Vec3 {
	v.DivInplace(v.Length())
	return v
}

func (v *Vec3) AddInplace(w Vec3)  {
	v[0] += w[0]
	v[1] += w[1]
	v[2] += w[2]
}

func (v Vec3) Add(w Vec3) Vec3 {
	v.AddInplace(w)
	return v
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

//region Hitable
type HitRecord struct {
	T      float64
	P      Vec3
	Normal Vec3
}

type Hitable interface {
	Hit(r Ray, tMin float64, tMax float64) (bool, *HitRecord)
}

type HitableList []Hitable

func (hl HitableList) Hit(r Ray, tMin float64, tMax float64) (bool, *HitRecord) {
	var bestHit *HitRecord
	hitAnything := false

	closestSoFar := tMax
	for _, hitable := range hl {
		if hit, hitRecord := hitable.Hit(r, tMin, closestSoFar); hit {
			hitAnything = true
			closestSoFar = hitRecord.T
			bestHit = hitRecord
		}
	}
	return hitAnything, bestHit
}

//endregion

//region Sphere
type Sphere struct {
	Center Vec3
	Radius float64
}

func (s Sphere) Hit(r Ray, tMin float64, tMax float64) (bool, *HitRecord) {
	oc := r.Origin().Sub(s.Center)
	a := Dot(r.Direction(), r.Direction())
	b := Dot(oc, r.Direction())
	c := Dot(oc, oc) - s.Radius*s.Radius
	discriminant := b*b - a*c
	if discriminant > 0 {
		temp := (-b - math.Sqrt(b*b-a*c)) / a
		if temp < tMax && temp > tMin {
			point := r.PointAtParameter(temp)
			normal := point.Sub(s.Center).Div(s.Radius)
			return true, &HitRecord{temp, point, normal}
		}

		temp = (-b + math.Sqrt(b*b-a*c)) / a
		if temp < tMax && temp > tMin {
			point := r.PointAtParameter(temp)
			normal := point.Sub(s.Center).Div(s.Radius)
			return true, &HitRecord{temp, point, normal}
		}
	}
	return false, nil
}

//endregion

func GetRay(u, v float64) Ray {
	lowerLeftCorner := Vec3{-2, -1, -1}
	horizontal := Vec3{4, 0, 0}
	vertical := Vec3{0, 2, 0}
	origin := Vec3{0, 0, 0}

	return Ray{origin, lowerLeftCorner.Add(horizontal.Mul(u)).Add(vertical.Mul(v))}
}

func Color(r Ray, world Hitable) Vec3 {
	if hit, hitRecord := world.Hit(r, 0, math.MaxFloat64); hit {
		return hitRecord.Normal.Add(Vec3{1, 1, 1}).Mul(0.5)
	} else {
		unitDirection := UnitVector(r.Direction())
		t := 0.5 * (unitDirection.Y() + 1.0)
		white := Vec3{1, 1, 1}
		blue := Vec3{0.5, 0.7, 1}

		return white.Mul(1 - t).Add(blue.Mul(t))
	}
}

func main() {
	const (
		nx = 200
		ny = 100
		ns = 100
	)

	world := HitableList{
		Sphere{Vec3{0, 0, -1}, 0.5},
		Sphere{Vec3{0, -100.5, -1}, 100},
	}

	img := image.NewRGBA(image.Rect(0, 0, nx, ny))

	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			col := Vec3{}
			for s := 0; s < ns; s++ {
				u := (float64(i) + rand.Float64()) / nx
				v := (float64(j) + rand.Float64()) / ny
				col.AddInplace(Color(GetRay(u, v), world))
			}
			col.DivInplace(ns)
			img.Set(i, ny-j-1, col.RGBAColor())
		}
	}

	f, _ := os.OpenFile("out.png", os.O_WRONLY|os.O_CREATE, 0600)
	defer f.Close()
	png.Encode(f, img)
}
