package main

import "math"

// Cube face indices. Layout convention (horizontal cross):
//
//	        +Y
//	-X      +Z      +X      -Z
//	        -Y
//
// Face-local coordinates: s right, t down, both in [0,1].
// u = 2s-1 (right), w = 1-2t (up). The mapping is chosen so that
// adjacent edges in the cross share identical 3D directions, which
// keeps orientation consistent and avoids flipped faces.
const (
	PosX = iota
	NegX
	PosY
	NegY
	PosZ
	NegZ
	numFaces
)

var FaceNames = [numFaces]string{"+X", "-X", "+Y", "-Y", "+Z", "-Z"}

// faceDir returns the (unnormalized) direction for face coordinates (s,t).
// It is also valid for s,t outside [0,1]; the direction then logically
// belongs to a neighbouring face, which is the key to seamless edge
// filtering: out-of-range texels are re-projected instead of clamped.
func faceDir(face int, s, t float64) Vec3 {
	u := 2*s - 1
	w := 1 - 2*t
	switch face {
	case PosX:
		return Vec3{1, w, -u}
	case NegX:
		return Vec3{-1, w, u}
	case PosY:
		return Vec3{u, 1, -w}
	case NegY:
		return Vec3{u, -1, w}
	case PosZ:
		return Vec3{u, w, 1}
	default: // NegZ
		return Vec3{-u, w, -1}
	}
}

// dirFace selects the face whose plane the direction pierces (major axis)
// and returns the face-local (s,t). This is the exact inverse of faceDir
// for directions on that face.
func dirFace(d Vec3) (face int, s, t float64) {
	ax, ay, az := math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z)
	var u, w float64
	switch {
	case ax >= ay && ax >= az:
		if d.X > 0 {
			face, u, w = PosX, -d.Z/ax, d.Y/ax
		} else {
			face, u, w = NegX, d.Z/ax, d.Y/ax
		}
	case ay >= ax && ay >= az:
		if d.Y > 0 {
			face, u, w = PosY, d.X/ay, -d.Z/ay
		} else {
			face, u, w = NegY, d.X/ay, d.Z/ay
		}
	default:
		if d.Z > 0 {
			face, u, w = PosZ, d.X/az, d.Y/az
		} else {
			face, u, w = NegZ, -d.X/az, d.Y/az
		}
	}
	return face, (u + 1) / 2, (1 - w) / 2
}
