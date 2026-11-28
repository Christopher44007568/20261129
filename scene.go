package main

type Scene struct {
	Shapes []Shape
	Lights Lighting
}

func buildCharacterScene(backlit bool) Scene {
	lights := studioLighting()
	if backlit {
		lights = backlitLighting()
	}
	return Scene{Shapes: characterShapes(), Lights: lights}
}

func characterShapes() []Shape {
	shapes := make([]Shape, 0, 36)

	shapes = append(shapes,
		Ellipsoid(V(0, 0.72, 0), V(1.46, 1.53, 0.78), MatJacket),
		RotatedEllipsoid(V(-1.16, 1.30, 0.01), V(0.59, 0.70, 0.61), rotationZ(0.20), MatJacket),
		RotatedEllipsoid(V(1.16, 1.30, 0.01), V(0.59, 0.70, 0.61), rotationZ(-0.20), MatJacket),
		Ellipsoid(V(0, 1.12, 0.61), V(0.37, 0.66, 0.25), MatShirt),
		RotatedEllipsoid(V(-0.73, 1.83, 0.34), V(0.36, 0.22, 0.30), rotationZ(-0.42), MatJacketDark),
		RotatedEllipsoid(V(0.73, 1.83, 0.34), V(0.36, 0.22, 0.30), rotationZ(0.42), MatJacketDark),
		Capsule(V(0, 1.97, 0.01), V(0, 2.33, 0.01), 0.43, MatSkin),
		Ellipsoid(V(0, 2.12, 0.01), V(0.76, 0.20, 0.68), MatScarf),
		Ellipsoid(V(-0.42, 1.99, 0.57), V(0.19, 0.20, 0.16), MatScarf),
		RotatedEllipsoid(V(-0.47, 1.68, 0.56), V(0.16, 0.43, 0.10), rotationZ(0.26), MatScarf),
	)

	shapes = append(shapes,
		Ellipsoid(V(0, 3.02, 0.02), V(1.12, 1.22, 1.02), MatSkin),
		Ellipsoid(V(-1.09, 3.02, 0.02), V(0.26, 0.40, 0.19), MatSkin),
		Ellipsoid(V(1.09, 3.02, 0.02), V(0.26, 0.40, 0.19), MatSkin),
		Ellipsoid(V(0, 3.12, -0.13), V(1.20, 1.27, 1.06), MatHair),
		RotatedEllipsoid(V(-0.31, 3.72, 0.79), V(0.47, 0.30, 0.24), rotationZ(-0.12), MatHair),
		RotatedEllipsoid(V(0.32, 3.76, 0.76), V(0.41, 0.27, 0.23), rotationZ(0.14), MatHair),
		RotatedEllipsoid(V(-0.76, 3.50, 0.61), V(0.28, 0.49, 0.24), rotationZ(-0.29), MatHair),
		RotatedEllipsoid(V(0.77, 3.50, 0.61), V(0.28, 0.49, 0.24), rotationZ(0.29), MatHair),
		Capsule(V(-0.99, 3.43, 0.30), V(-1.14, 2.35, 0.26), 0.27, MatHair),
		Capsule(V(0.99, 3.43, 0.30), V(1.14, 2.35, 0.26), 0.27, MatHair),
		Capsule(V(0.48, 4.16, 0.17), V(0.79, 4.42, 0.11), 0.12, MatHair),
	)

	shapes = append(shapes,
		Ellipsoid(V(-0.39, 3.08, 0.99), V(0.23, 0.28, 0.105), MatEyeWhite),
		Ellipsoid(V(0.39, 3.08, 0.99), V(0.23, 0.28, 0.105), MatEyeWhite),
		Ellipsoid(V(-0.37, 3.06, 1.072), V(0.125, 0.175, 0.050), MatIris),
		Ellipsoid(V(0.37, 3.06, 1.072), V(0.125, 0.175, 0.050), MatIris),
		Ellipsoid(V(-0.325, 3.13, 1.116), V(0.043, 0.052, 0.018), MatEyeWhite),
		Ellipsoid(V(0.415, 3.13, 1.116), V(0.043, 0.052, 0.018), MatEyeWhite),
		Capsule(V(-0.60, 3.46, 0.91), V(-0.20, 3.50, 0.98), 0.047, MatHair),
		Capsule(V(0.20, 3.50, 0.98), V(0.60, 3.46, 0.91), 0.047, MatHair),
		Ellipsoid(V(0, 2.85, 1.006), V(0.065, 0.075, 0.052), MatSkin),
		Ellipsoid(V(0, 2.58, 1.007), V(0.17, 0.065, 0.048), MatMouth),
		Ellipsoid(V(-0.68, 2.67, 0.88), V(0.19, 0.10, 0.038), MatBlush),
		Ellipsoid(V(0.68, 2.67, 0.88), V(0.19, 0.10, 0.038), MatBlush),
		Ellipsoid(V(0, 1.35, 0.825), V(0.050, 0.050, 0.032), MatButton),
		Ellipsoid(V(0, 1.14, 0.842), V(0.050, 0.050, 0.032), MatButton),
	)

	return shapes
}
