package game

// Vec3 is an integer point or direction on the 3D grid.
type Vec3 struct{ X, Y, Z int }

func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Neg() Vec3       { return Vec3{-a.X, -a.Y, -a.Z} }

// In reports whether a lies inside the cube [0,n)^3.
func (a Vec3) In(n int) bool {
	return a.X >= 0 && a.X < n && a.Y >= 0 && a.Y < n && a.Z >= 0 && a.Z < n
}

// Mat3 is an integer 3x3 matrix. All matrices used by the game are
// rotations by multiples of 90°, so entries are always -1, 0 or 1.
type Mat3 [3][3]int

func Identity() Mat3 { return Mat3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}} }

func (m Mat3) Apply(v Vec3) Vec3 {
	return Vec3{
		m[0][0]*v.X + m[0][1]*v.Y + m[0][2]*v.Z,
		m[1][0]*v.X + m[1][1]*v.Y + m[1][2]*v.Z,
		m[2][0]*v.X + m[2][1]*v.Y + m[2][2]*v.Z,
	}
}

func (m Mat3) Mul(o Mat3) Mat3 {
	var r Mat3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				r[i][j] += m[i][k] * o[k][j]
			}
		}
	}
	return r
}

// T returns the transpose, which is the inverse for a rotation.
func (m Mat3) T() Mat3 {
	var r Mat3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			r[i][j] = m[j][i]
		}
	}
	return r
}

// Screen space: X points right, Y points up, Z points into the screen
// (larger Z = farther from the viewer).
var (
	// yawRight spins the world about the screen's vertical axis so the
	// near face swings to the right: x' = -z, z' = x.
	yawRight = Mat3{{0, 0, -1}, {0, 1, 0}, {1, 0, 0}}
	// pitchUp spins the world about the screen's horizontal axis so the
	// near face swings up: y' = -z, z' = y.
	pitchUp = Mat3{{1, 0, 0}, {0, 0, -1}, {0, 1, 0}}
)
