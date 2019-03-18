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

func (v *Vec3) MulElementwiseInplace(w Vec3) {
	v[0] *= w[0]
	v[1] *= w[1]
	v[2] *= w[2]
}

func (v Vec3) MulElementwise(w Vec3) Vec3 {
	v.MulElementwiseInplace(w)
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

func (v *Vec3) AddInplace(w Vec3) {
	v[0] += w[0]
	v[1] += w[1]
	v[2] += w[2]
}

func (v Vec3) Add(w Vec3) Vec3 {
	v.AddInplace(w)
	return v
}

func (v *Vec3) SubInplace(w Vec3) {
	v[0] -= w[0]
	v[1] -= w[1]
	v[2] -= w[2]
}

func (v Vec3) Sub(w Vec3) Vec3 {
	v.SubInplace(w)
	return v
}

func Dot(v, w Vec3) float64 {
	return v[0]*w[0] + v[1]*w[1] + v[2]*w[2]
}

func Cross(v, w Vec3) Vec3 {
	return Vec3{
		v[1]*w[2] - v[2]*w[1],
		-(v[0]*w[2] - v[2]*w[0]),
		v[0]*w[1] - v[1]*w[0],
	}
}

func (v Vec3) RGBAColor(invGamma float64) color.RGBA {
	ir := uint8(math.Pow(v[0], invGamma) * 255.99)
	ig := uint8(math.Pow(v[1], invGamma) * 255.99)
	ib := uint8(math.Pow(v[2], invGamma) * 255.99)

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
	Mat    Material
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
		if ok, hitRecord := hitable.Hit(r, tMin, closestSoFar); ok {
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
	Center   Vec3
	Radius   float64
	Material Material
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
			return true, &HitRecord{temp, point, normal, s.Material}
		}

		temp = (-b + math.Sqrt(b*b-a*c)) / a
		if temp < tMax && temp > tMin {
			point := r.PointAtParameter(temp)
			normal := point.Sub(s.Center).Div(s.Radius)
			return true, &HitRecord{temp, point, normal, s.Material}
		}
	}
	return false, nil
}

//endregion

//region Material
type Material interface {
	Scatter(rIn Ray, rec HitRecord) (bool, *Vec3, *Ray)
}

type Lambertian struct {
	Albedo Vec3
}

func (l Lambertian) Scatter(rIn Ray, rec HitRecord) (bool, *Vec3, *Ray) {
	target := rec.P.Add(rec.Normal).Add(RandomInUnitSphere())
	scattered := Ray{rec.P, target.Sub(rec.P)}
	attenuation := l.Albedo
	return true, &attenuation, &scattered
}

type Metal struct {
	Albedo Vec3
	Fuzz   float64
}

func (m Metal) Scatter(rIn Ray, rec HitRecord) (bool, *Vec3, *Ray) {
	reflected := Reflect(UnitVector(rIn.Direction()), rec.Normal)
	scattered := Ray{rec.P, reflected.Add(RandomInUnitSphere().Mul(m.Fuzz))}
	attenuation := m.Albedo
	didScatter := Dot(scattered.Direction(), rec.Normal) > 0
	return didScatter, &attenuation, &scattered
}

type Dielectric struct {
	refIdx float64
}

func (d Dielectric) Scatter(rIn Ray, rec HitRecord) (bool, *Vec3, *Ray) {
	attenuation := Vec3{1, 1, 1}

	var (
		outwardNormal Vec3
		niOverNt      float64
		cosine        float64
	)
	if Dot(rIn.Direction(), rec.Normal) > 0 {
		outwardNormal = rec.Normal.Mul(-1)
		niOverNt = d.refIdx
		cosine = d.refIdx * Dot(rIn.Direction(), rec.Normal) / rIn.Direction().Length()
	} else {
		outwardNormal = rec.Normal
		niOverNt = 1 / d.refIdx
		cosine = -Dot(rIn.Direction(), rec.Normal) / rIn.Direction().Length()
	}

	var (
		reflectProb float64
		direction   Vec3
	)
	if ok, refracted := Refract(rIn.Direction(), outwardNormal, niOverNt); ok {
		reflectProb = Schlick(cosine, d.refIdx)
		direction = *refracted
	} else {
		reflectProb = 1.0
		// This automatically causes ray to go in the reflective direction:
		// direction = Reflect(rIn.Direction(), rec.Normal)
	}

	if rand.Float64() < reflectProb {
		direction = Reflect(rIn.Direction(), rec.Normal)
	}
	scattered := Ray{rec.P, direction}

	return true, &attenuation, &scattered
}

//endregion

//region Camera
type Camera struct {
	origin          Vec3
	lowerLeftCorner Vec3
	horizontal      Vec3
	vertical        Vec3
	u               Vec3
	v               Vec3
	lensRadius      float64
}

func NewCamera(lookFrom, lookAt, vup Vec3, vfov, aspect, aperture, focusDist float64) Camera {
	theta := vfov * math.Pi / 180
	halfHeight := math.Tan(theta / 2)
	halfWidth := aspect * halfHeight

	w := UnitVector(lookFrom.Sub(lookAt))
	u := UnitVector(Cross(vup, w))
	v := Cross(w, u)

	return Camera{
		origin:          lookFrom,
		lowerLeftCorner: lookFrom.Sub(u.Mul(halfWidth * focusDist)).Sub(v.Mul(halfHeight * focusDist)).Sub(w.Mul(focusDist)),
		horizontal:      u.Mul(2 * halfWidth * focusDist),
		vertical:        v.Mul(2 * halfHeight * focusDist),
		u:               u,
		v:               v,
		lensRadius:      aperture / 2,
	}
}

func (c Camera) GetRay(s, t float64) Ray {
	rd := RandomInUnitDisk().Mul(c.lensRadius)
	offset := c.u.Mul(rd.X()).Add(c.v.Mul(rd.Y()))
	return Ray{c.origin.Add(offset),
		c.lowerLeftCorner.Add(c.horizontal.Mul(s)).Add(c.vertical.Mul(t)).Sub(c.origin).Sub(offset)}
}

//endregion

func RandomInUnitSphere() Vec3 {
	res := Vec3{1, 0, 0}
	for res.LengthSquared() >= 1.0 {
		res = Vec3{rand.Float64(), rand.Float64(), rand.Float64()}.Mul(2).Sub(Vec3{1, 1, 1})
	}
	return res
}

func RandomInUnitDisk() Vec3 {
	res := Vec3{1, 0, 0}
	for res.LengthSquared() >= 1.0 {
		res = Vec3{rand.Float64(), rand.Float64(), 0}.Mul(2).Sub(Vec3{1, 1, 0})
	}
	return res
}

func Reflect(v, n Vec3) Vec3 {
	return v.Sub(n.Mul(2 * Dot(v, n)))
}

func Refract(v, n Vec3, niOverNt float64) (bool, *Vec3) {
	uv := UnitVector(v)
	dt := Dot(uv, n)
	discriminant := 1 - niOverNt*niOverNt*(1-dt*dt)
	if discriminant > 0 {
		refracted := uv.Sub(n.Mul(dt)).Mul(niOverNt).Sub(n.Mul(math.Sqrt(discriminant)))
		return true, &refracted
	} else {
		return false, nil
	}
}

func Schlick(cosine, refIdx float64) float64 {
	r0 := (1 - refIdx) / (1 + refIdx)
	r0 *= r0
	return r0 + (1-r0)*math.Pow(1-cosine, 5)
}

func Color(r Ray, world Hitable, depth int) Vec3 {
	black := Vec3{0, 0, 0}
	if ok, rec := world.Hit(r, 0.001, math.MaxFloat64); ok {
		if depth < 50 {
			if ok, attenuation, scattered := rec.Mat.Scatter(r, *rec); ok {
				return Color(*scattered, world, depth+1).MulElementwise(*attenuation)
			} else {
				return black
			}
		} else {
			return black
		}
	} else {
		unitDirection := UnitVector(r.Direction())
		t := 0.5 * (unitDirection.Y() + 1.0)
		white := Vec3{1, 1, 1}
		blue := Vec3{0.5, 0.7, 1}

		return white.Mul(1 - t).Add(blue.Mul(t))
	}
}

func RandomScene() HitableList {
	list := make(HitableList, 0, 500)
	list = append(list, Sphere{Vec3{0, -1000, 0}, 1000, Lambertian{Vec3{.5, .5, .5}}})

	for a := -11; a < 11; a++ {
		for b := -11; b < 11; b++ {
			chooseMat := rand.Float64()
			center := Vec3{float64(a) + 0.9*rand.Float64(), .2, float64(b) + 0.9*rand.Float64()}
			if center.Sub(Vec3{4, .2, 0}).Length() > 0.9 {
				if chooseMat < .8 {
					// diffuse
					list = append(list, Sphere{center, .2, Lambertian{
						Vec3{rand.Float64() * rand.Float64(),
							rand.Float64() * rand.Float64(),
							rand.Float64() * rand.Float64()}}})
				} else if chooseMat < .95 {
					// metal
					list = append(list, Sphere{center, .2, Metal{
						Vec3{.5 * (1 + rand.Float64()),
							.5 * (1 + rand.Float64()),
							.5 * (1 + rand.Float64())},
						0.5 * rand.Float64(),
					}})
				} else {
					// glass
					list = append(list, Sphere{center, .2, Dielectric{1.5}})
				}
			}
		}
	}

	list = append(list, Sphere{Vec3{0, 1, 0}, 1, Dielectric{1.5}})
	list = append(list, Sphere{Vec3{-4, 1, 0}, 1, Lambertian{Vec3{.4, .2, .1}}})
	list = append(list, Sphere{Vec3{4, 1, 0}, 1, Metal{Vec3{.7, .6, .5}, 0}})

	return list
}

func main() {
	const (
		nx       = 200
		ny       = 100
		ns       = 100
		gamma    = 2
		invGamma = 1.0 / gamma
	)

	world := RandomScene()

	lookFrom := Vec3{13, 2, 3}
	LookAt := Vec3{0, 0, 0}
	distToFocus := 10.0
	aperture := 0.1
	cam := NewCamera(lookFrom, LookAt, Vec3{0, 1, 0}, 20, nx/ny, aperture, distToFocus)

	ch := make(chan Vec3, ns)
	img := image.NewRGBA(image.Rect(0, 0, nx, ny))

	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			col := Vec3{}
			for s := 0; s < ns; s++ {
				go func(i, j int) {
					u := (float64(i) + rand.Float64()) / nx
					v := (float64(j) + rand.Float64()) / ny
					ch <- Color(cam.GetRay(u, v), world, 0)
				}(i, j)
			}
			for s := 0; s < ns; s++ {
				col.AddInplace(<-ch)
			}
			col.DivInplace(ns)
			img.Set(i, ny-j-1, col.RGBAColor(invGamma))
		}
	}

	f, _ := os.OpenFile("out.png", os.O_WRONLY|os.O_CREATE, 0600)
	defer f.Close()
	png.Encode(f, img)
}
