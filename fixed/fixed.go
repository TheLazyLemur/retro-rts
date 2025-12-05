// Package fixed provides Q16.16 fixed-point arithmetic for deterministic game logic.
// All game state should use Fixed instead of float32 to ensure identical results
// across different CPUs and platforms.
package fixed

// Fixed is a Q16.16 fixed-point number stored as int32.
// 16 bits for the integer part, 16 bits for the fractional part.
// Range: -32768.0 to 32767.99998 (approximately)
// Precision: 1/65536 ≈ 0.000015
type Fixed int32

const (
	shift = 16
	one   = 1 << shift // 65536

	// Common constants
	Zero     Fixed = 0
	One      Fixed = one
	Half     Fixed = one / 2
	Two      Fixed = one * 2
	Ten      Fixed = one * 10
	Hundred  Fixed = one * 100
	Thousand Fixed = one * 1000
)

// FromInt converts an integer to Fixed.
func FromInt(i int) Fixed {
	return Fixed(i << shift)
}

// FromFloat converts a float32 to Fixed.
// Only use this for initialization, not in game logic.
func FromFloat(f float32) Fixed {
	return Fixed(f * float32(one))
}

// ToInt returns the integer part of a Fixed number.
func (f Fixed) ToInt() int {
	return int(f >> shift)
}

// ToFloat converts Fixed to float32.
// Only use this for rendering, not in game logic.
func (f Fixed) ToFloat() float32 {
	return float32(f) / float32(one)
}

// Add returns a + b.
func (a Fixed) Add(b Fixed) Fixed {
	return a + b
}

// Sub returns a - b.
func (a Fixed) Sub(b Fixed) Fixed {
	return a - b
}

// Mul returns a * b.
func (a Fixed) Mul(b Fixed) Fixed {
	// Use int64 to avoid overflow during multiplication
	return Fixed((int64(a) * int64(b)) >> shift)
}

// Div returns a / b.
func (a Fixed) Div(b Fixed) Fixed {
	if b == 0 {
		return 0
	}
	// Shift a left first, then divide to maintain precision
	return Fixed((int64(a) << shift) / int64(b))
}

// Neg returns -a.
func (a Fixed) Neg() Fixed {
	return -a
}

// Abs returns |a|.
func (a Fixed) Abs() Fixed {
	if a < 0 {
		return -a
	}
	return a
}

// Floor returns the largest integer <= a.
func (a Fixed) Floor() Fixed {
	return a & ^(one - 1)
}

// Ceil returns the smallest integer >= a.
func (a Fixed) Ceil() Fixed {
	return (a + one - 1) & ^(one - 1)
}

// Round returns the nearest integer to a.
func (a Fixed) Round() Fixed {
	return (a + Half) & ^(one - 1)
}

// Min returns the smaller of a and b.
func Min(a, b Fixed) Fixed {
	if a < b {
		return a
	}
	return b
}

// Max returns the larger of a and b.
func Max(a, b Fixed) Fixed {
	if a > b {
		return a
	}
	return b
}

// Clamp returns a clamped to the range [min, max].
func Clamp(a, min, max Fixed) Fixed {
	if a < min {
		return min
	}
	if a > max {
		return max
	}
	return a
}

// Sqrt returns the square root of a using Newton-Raphson iteration.
// Returns 0 for negative inputs.
func Sqrt(a Fixed) Fixed {
	if a <= 0 {
		return 0
	}

	// Initial guess: a/2 or 1, whichever is larger
	x := a >> 1
	if x < One {
		x = One
	}

	// Newton-Raphson: x = (x + a/x) / 2
	// 8 iterations is sufficient for Q16.16 precision
	for i := 0; i < 8; i++ {
		x = (x + a.Div(x)) >> 1
	}
	return x
}

// InvSqrt returns 1/sqrt(a).
// Returns 0 for non-positive inputs.
func InvSqrt(a Fixed) Fixed {
	s := Sqrt(a)
	if s == 0 {
		return 0
	}
	return One.Div(s)
}

// MulInt returns a * i where i is a regular integer.
// More efficient than converting i to Fixed first.
func (a Fixed) MulInt(i int) Fixed {
	return Fixed(int64(a) * int64(i))
}

// DivInt returns a / i where i is a regular integer.
// More efficient than converting i to Fixed first.
func (a Fixed) DivInt(i int) Fixed {
	if i == 0 {
		return 0
	}
	return Fixed(int64(a) / int64(i))
}

// Lerp returns linear interpolation between a and b by t (where t is 0-1 in Fixed).
func Lerp(a, b, t Fixed) Fixed {
	return a.Add(b.Sub(a).Mul(t))
}

// Sign returns -1, 0, or 1 depending on the sign of a.
func (a Fixed) Sign() int {
	if a < 0 {
		return -1
	}
	if a > 0 {
		return 1
	}
	return 0
}

// Lt returns true if a < b.
func (a Fixed) Lt(b Fixed) bool {
	return a < b
}

// Lte returns true if a <= b.
func (a Fixed) Lte(b Fixed) bool {
	return a <= b
}

// Gt returns true if a > b.
func (a Fixed) Gt(b Fixed) bool {
	return a > b
}

// Gte returns true if a >= b.
func (a Fixed) Gte(b Fixed) bool {
	return a >= b
}

// Eq returns true if a == b.
func (a Fixed) Eq(b Fixed) bool {
	return a == b
}

// Vec2 is a 2D vector with fixed-point components.
type Vec2 struct {
	X, Y Fixed
}

// Vec2 constructors
func NewVec2(x, y Fixed) Vec2             { return Vec2{x, y} }
func Vec2FromInt(x, y int) Vec2           { return Vec2{FromInt(x), FromInt(y)} }
func Vec2FromFloat(x, y float32) Vec2     { return Vec2{FromFloat(x), FromFloat(y)} }
func Vec2Zero() Vec2                      { return Vec2{} }
func Vec2One() Vec2                       { return Vec2{One, One} }

// Basic operations
func (a Vec2) Add(b Vec2) Vec2            { return Vec2{a.X.Add(b.X), a.Y.Add(b.Y)} }
func (a Vec2) Sub(b Vec2) Vec2            { return Vec2{a.X.Sub(b.X), a.Y.Sub(b.Y)} }
func (a Vec2) Mul(s Fixed) Vec2           { return Vec2{a.X.Mul(s), a.Y.Mul(s)} }
func (a Vec2) Div(s Fixed) Vec2           { return Vec2{a.X.Div(s), a.Y.Div(s)} }
func (a Vec2) Neg() Vec2                  { return Vec2{a.X.Neg(), a.Y.Neg()} }

// Dot returns the dot product of a and b.
func (a Vec2) Dot(b Vec2) Fixed           { return a.X.Mul(b.X).Add(a.Y.Mul(b.Y)) }

// LenSq returns the squared length of the vector.
func (a Vec2) LenSq() Fixed               { return a.Dot(a) }

// Len returns the length of the vector.
func (a Vec2) Len() Fixed                 { return Sqrt(a.LenSq()) }

// Normalized returns a unit vector in the same direction.
func (a Vec2) Normalized() Vec2 {
	lenSq := a.LenSq()
	if lenSq == Zero {
		return Vec2{}
	}
	inv := InvSqrt(lenSq)
	return Vec2{a.X.Mul(inv), a.Y.Mul(inv)}
}

// DistSq returns the squared distance between two points.
func (a Vec2) DistSq(b Vec2) Fixed        { return a.Sub(b).LenSq() }

// Dist returns the distance between two points.
func (a Vec2) Dist(b Vec2) Fixed          { return Sqrt(a.DistSq(b)) }

// Angle returns the angle of the vector from positive X axis.
func (a Vec2) Angle() Fixed               { return Atan2(a.Y, a.X) }

// Rotated returns the vector rotated by angle (in turns).
func (a Vec2) Rotated(angle Fixed) Vec2 {
	c := Cos(angle)
	s := Sin(angle)
	return Vec2{
		a.X.Mul(c).Sub(a.Y.Mul(s)),
		a.X.Mul(s).Add(a.Y.Mul(c)),
	}
}

// Lerp returns linear interpolation between a and b by t.
func (a Vec2) Lerp(b Vec2, t Fixed) Vec2 {
	return Vec2{
		Lerp(a.X, b.X, t),
		Lerp(a.Y, b.Y, t),
	}
}

// Vec3 is a 3D vector with fixed-point components.
type Vec3 struct {
	X, Y, Z Fixed
}

// Vec3 constructors
func NewVec3(x, y, z Fixed) Vec3          { return Vec3{x, y, z} }
func Vec3FromInt(x, y, z int) Vec3        { return Vec3{FromInt(x), FromInt(y), FromInt(z)} }
func Vec3FromFloat(x, y, z float32) Vec3  { return Vec3{FromFloat(x), FromFloat(y), FromFloat(z)} }
func Vec3Zero() Vec3                      { return Vec3{} }
func Vec3One() Vec3                       { return Vec3{One, One, One} }

// Basic operations
func (a Vec3) Add(b Vec3) Vec3            { return Vec3{a.X.Add(b.X), a.Y.Add(b.Y), a.Z.Add(b.Z)} }
func (a Vec3) Sub(b Vec3) Vec3            { return Vec3{a.X.Sub(b.X), a.Y.Sub(b.Y), a.Z.Sub(b.Z)} }
func (a Vec3) Mul(s Fixed) Vec3           { return Vec3{a.X.Mul(s), a.Y.Mul(s), a.Z.Mul(s)} }
func (a Vec3) Div(s Fixed) Vec3           { return Vec3{a.X.Div(s), a.Y.Div(s), a.Z.Div(s)} }
func (a Vec3) Neg() Vec3                  { return Vec3{a.X.Neg(), a.Y.Neg(), a.Z.Neg()} }

// Dot returns the dot product of a and b.
func (a Vec3) Dot(b Vec3) Fixed           { return a.X.Mul(b.X).Add(a.Y.Mul(b.Y)).Add(a.Z.Mul(b.Z)) }

// Cross returns the cross product of a and b.
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		a.Y.Mul(b.Z).Sub(a.Z.Mul(b.Y)),
		a.Z.Mul(b.X).Sub(a.X.Mul(b.Z)),
		a.X.Mul(b.Y).Sub(a.Y.Mul(b.X)),
	}
}

// LenSq returns the squared length of the vector.
func (a Vec3) LenSq() Fixed               { return a.Dot(a) }

// Len returns the length of the vector.
func (a Vec3) Len() Fixed                 { return Sqrt(a.LenSq()) }

// Normalized returns a unit vector in the same direction.
func (a Vec3) Normalized() Vec3 {
	lenSq := a.LenSq()
	if lenSq == Zero {
		return Vec3{}
	}
	inv := InvSqrt(lenSq)
	return Vec3{a.X.Mul(inv), a.Y.Mul(inv), a.Z.Mul(inv)}
}

// DistSq returns the squared distance between two points.
func (a Vec3) DistSq(b Vec3) Fixed        { return a.Sub(b).LenSq() }

// Dist returns the distance between two points.
func (a Vec3) Dist(b Vec3) Fixed          { return Sqrt(a.DistSq(b)) }

// Lerp returns linear interpolation between a and b by t.
func (a Vec3) Lerp(b Vec3, t Fixed) Vec3 {
	return Vec3{
		Lerp(a.X, b.X, t),
		Lerp(a.Y, b.Y, t),
		Lerp(a.Z, b.Z, t),
	}
}

// XY returns the X and Y components as a Vec2.
func (a Vec3) XY() Vec2                   { return Vec2{a.X, a.Y} }

// Angle constants (angles are in "turns" where One = 360°)
var (
	Angle90  = One.DivInt(4)  // 90° = 0.25 turns
	Angle180 = One.DivInt(2)  // 180° = 0.5 turns
	Angle270 = Angle90.MulInt(3)
	Angle360 = One // Full rotation
)

// sinTable contains 256 entries for sin(0°) to sin(360°).
// Values are Q16.16 fixed-point.
var sinTable = [256]Fixed{
	0, 1608, 3216, 4821, 6424, 8022, 9616, 11204,
	12785, 14359, 15924, 17479, 19024, 20557, 22078, 23586,
	25080, 26558, 28020, 29466, 30893, 32303, 33692, 35062,
	36410, 37736, 39040, 40320, 41576, 42806, 44011, 45190,
	46341, 47464, 48559, 49624, 50660, 51665, 52639, 53581,
	54491, 55368, 56212, 57022, 57798, 58538, 59244, 59914,
	60547, 61145, 61705, 62228, 62714, 63162, 63572, 63944,
	64277, 64571, 64827, 65043, 65220, 65358, 65457, 65516,
	65536, 65516, 65457, 65358, 65220, 65043, 64827, 64571,
	64277, 63944, 63572, 63162, 62714, 62228, 61705, 61145,
	60547, 59914, 59244, 58538, 57798, 57022, 56212, 55368,
	54491, 53581, 52639, 51665, 50660, 49624, 48559, 47464,
	46341, 45190, 44011, 42806, 41576, 40320, 39040, 37736,
	36410, 35062, 33692, 32303, 30893, 29466, 28020, 26558,
	25080, 23586, 22078, 20557, 19024, 17479, 15924, 14359,
	12785, 11204, 9616, 8022, 6424, 4821, 3216, 1608,
	0, -1608, -3216, -4821, -6424, -8022, -9616, -11204,
	-12785, -14359, -15924, -17479, -19024, -20557, -22078, -23586,
	-25080, -26558, -28020, -29466, -30893, -32303, -33692, -35062,
	-36410, -37736, -39040, -40320, -41576, -42806, -44011, -45190,
	-46341, -47464, -48559, -49624, -50660, -51665, -52639, -53581,
	-54491, -55368, -56212, -57022, -57798, -58538, -59244, -59914,
	-60547, -61145, -61705, -62228, -62714, -63162, -63572, -63944,
	-64277, -64571, -64827, -65043, -65220, -65358, -65457, -65516,
	-65536, -65516, -65457, -65358, -65220, -65043, -64827, -64571,
	-64277, -63944, -63572, -63162, -62714, -62228, -61705, -61145,
	-60547, -59914, -59244, -58538, -57798, -57022, -56212, -55368,
	-54491, -53581, -52639, -51665, -50660, -49624, -48559, -47464,
	-46341, -45190, -44011, -42806, -41576, -40320, -39040, -37736,
	-36410, -35062, -33692, -32303, -30893, -29466, -28020, -26558,
	-25080, -23586, -22078, -20557, -19024, -17479, -15924, -14359,
	-12785, -11204, -9616, -8022, -6424, -4821, -3216, -1608,
}

// Sin returns the sine of angle.
// Angle is in "turns" where One = 360° (full rotation).
// Example: Sin(Angle90) returns One (sin 90° = 1)
func Sin(angle Fixed) Fixed {
	// Normalize angle to 0-One range
	angle = angle % One
	if angle < 0 {
		angle += One
	}
	// Convert to 0-255 table index
	idx := (angle * 256 / One) & 255
	return sinTable[idx]
}

// Cos returns the cosine of angle.
// Angle is in "turns" where One = 360° (full rotation).
func Cos(angle Fixed) Fixed {
	return Sin(angle + Angle90)
}

// atanTable contains 256 entries for atan(0/255) to atan(255/255).
// Values are Q16.16 fixed-point, representing angle in turns (0 to 0.125 turns = 0° to 45°).
// Computed as: round(atan(i/255) / (2*pi) * 65536)
var atanTable = [256]Fixed{
	0, 41, 82, 123, 164, 205, 245, 286,
	327, 368, 409, 449, 490, 531, 571, 612,
	652, 693, 733, 774, 814, 854, 895, 935,
	975, 1015, 1055, 1095, 1135, 1175, 1215, 1255,
	1294, 1334, 1374, 1413, 1453, 1492, 1531, 1571,
	1610, 1649, 1688, 1727, 1766, 1805, 1844, 1882,
	1921, 1959, 1998, 2036, 2075, 2113, 2151, 2189,
	2227, 2265, 2303, 2341, 2378, 2416, 2453, 2491,
	2528, 2565, 2602, 2639, 2676, 2713, 2750, 2787,
	2823, 2860, 2896, 2932, 2969, 3005, 3041, 3077,
	3113, 3148, 3184, 3220, 3255, 3291, 3326, 3361,
	3396, 3431, 3466, 3501, 3536, 3570, 3605, 3639,
	3674, 3708, 3742, 3776, 3810, 3844, 3878, 3911,
	3945, 3978, 4012, 4045, 4078, 4111, 4144, 4177,
	4210, 4242, 4275, 4307, 4340, 4372, 4404, 4436,
	4468, 4500, 4532, 4563, 4595, 4626, 4658, 4689,
	4720, 4751, 4782, 4813, 4844, 4874, 4905, 4935,
	4966, 4996, 5026, 5056, 5086, 5116, 5146, 5176,
	5205, 5235, 5264, 5294, 5323, 5352, 5381, 5410,
	5439, 5468, 5497, 5525, 5554, 5582, 5611, 5639,
	5667, 5695, 5723, 5751, 5779, 5807, 5834, 5862,
	5889, 5917, 5944, 5971, 5998, 6025, 6052, 6079,
	6106, 6132, 6159, 6186, 6212, 6238, 6265, 6291,
	6317, 6343, 6369, 6395, 6420, 6446, 6472, 6497,
	6523, 6548, 6573, 6599, 6624, 6649, 6674, 6699,
	6724, 6748, 6773, 6798, 6822, 6847, 6871, 6895,
	6920, 6944, 6968, 6992, 7016, 7040, 7064, 7087,
	7111, 7135, 7158, 7182, 7205, 7228, 7252, 7275,
	7298, 7321, 7344, 7367, 7389, 7412, 7435, 7457,
	7480, 7502, 7525, 7547, 7569, 7592, 7614, 7636,
	7658, 7680, 7702, 7723, 7745, 7767, 7788, 7810,
	7831, 7853, 7874, 7895, 7917, 7938, 7959, 8192,
}

// Atan2 returns the angle from the positive X axis to the point (x, y).
// Result is in "turns" where One = 360° (full rotation).
// Returns angle in range [0, One) i.e., [0°, 360°).
func Atan2(y, x Fixed) Fixed {
	if x == 0 && y == 0 {
		return 0
	}

	// Get absolute values
	ax := x.Abs()
	ay := y.Abs()

	// Determine octant and compute base angle
	var angle Fixed
	if ax >= ay {
		// |x| >= |y|, use y/x
		if ax == 0 {
			angle = 0
		} else {
			// Compute ratio as integer 0-255 for table lookup
			ratio := int((int64(ay) * 255) / int64(ax))
			if ratio > 255 {
				ratio = 255
			}
			angle = atanTable[ratio]
		}
	} else {
		// |y| > |x|, use x/y and subtract from 90°
		ratio := int((int64(ax) * 255) / int64(ay))
		if ratio > 255 {
			ratio = 255
		}
		angle = Angle90 - atanTable[ratio]
	}

	// Adjust for quadrant
	if x < 0 {
		angle = Angle180 - angle
	}
	if y < 0 {
		angle = -angle
		if angle < 0 {
			angle += One
		}
	}

	return angle
}
