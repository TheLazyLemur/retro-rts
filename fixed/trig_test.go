package fixed

import (
	"math"
	"testing"
)

func TestSin(t *testing.T) {
	tests := []struct {
		name     string
		angle    Fixed
		expected float32
		tolerance float32
	}{
		{"0°", Zero, 0, 0.01},
		{"90°", Angle90, 1, 0.01},
		{"180°", Angle180, 0, 0.01},
		{"270°", Angle270, -1, 0.01},
		{"45°", Angle90.DivInt(2), 0.707, 0.02},
		{"30°", One.DivInt(12), 0.5, 0.02},
		{"-90° (270°)", Angle90.Neg(), -1, 0.01},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Sin(tc.angle).ToFloat()
			diff := result - tc.expected
			if diff < 0 {
				diff = -diff
			}
			if diff > tc.tolerance {
				t.Errorf("Sin(%s) = %.4f, expected %.4f (diff %.4f)", tc.name, result, tc.expected, diff)
			}
		})
	}
}

func TestCos(t *testing.T) {
	tests := []struct {
		name     string
		angle    Fixed
		expected float32
		tolerance float32
	}{
		{"0°", Zero, 1, 0.01},
		{"90°", Angle90, 0, 0.01},
		{"180°", Angle180, -1, 0.01},
		{"270°", Angle270, 0, 0.01},
		{"45°", Angle90.DivInt(2), 0.707, 0.02},
		{"60°", One.DivInt(6), 0.5, 0.02},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Cos(tc.angle).ToFloat()
			diff := result - tc.expected
			if diff < 0 {
				diff = -diff
			}
			if diff > tc.tolerance {
				t.Errorf("Cos(%s) = %.4f, expected %.4f (diff %.4f)", tc.name, result, tc.expected, diff)
			}
		})
	}
}

func TestAtan2(t *testing.T) {
	tests := []struct {
		name     string
		x, y     Fixed
		expected float32 // in degrees
		tolerance float32
	}{
		{"right", One, Zero, 0, 2},
		{"up", Zero, One, 90, 2},
		{"left", One.Neg(), Zero, 180, 2},
		{"down", Zero, One.Neg(), 270, 2},
		{"up-right 45°", One, One, 45, 2},
		{"up-left 135°", One.Neg(), One, 135, 2},
		{"down-left 225°", One.Neg(), One.Neg(), 225, 2},
		{"down-right 315°", One, One.Neg(), 315, 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Atan2(tc.y, tc.x)
			resultDegrees := result.ToFloat() * 360
			diff := resultDegrees - tc.expected
			if diff < 0 {
				diff = -diff
			}
			// Handle wraparound at 360
			if diff > 180 {
				diff = 360 - diff
			}
			if diff > tc.tolerance {
				t.Errorf("Atan2(%v, %v) = %.1f°, expected %.1f° (diff %.1f°)",
					tc.y.ToFloat(), tc.x.ToFloat(), resultDegrees, tc.expected, diff)
			}
		})
	}
}

func TestSinCosIdentity(t *testing.T) {
	// sin²(x) + cos²(x) = 1
	for i := 0; i < 256; i++ {
		angle := FromInt(i).Mul(One).DivInt(256)
		s := Sin(angle)
		c := Cos(angle)
		sum := s.Mul(s).Add(c.Mul(c))
		expected := One
		diff := (sum - expected).Abs()
		// Allow some tolerance due to fixed-point precision
		if diff > FromFloat(0.01) {
			t.Errorf("sin²(%d/256) + cos²(%d/256) = %.4f, expected 1.0", i, i, sum.ToFloat())
		}
	}
}

func TestAtan2SinCosRoundtrip(t *testing.T) {
	// For various angles, compute sin/cos then recover angle via atan2
	for i := 0; i < 256; i += 8 {
		original := FromInt(i).Mul(One).DivInt(256)
		s := Sin(original)
		c := Cos(original)
		recovered := Atan2(s, c)

		// Compare angles (handling wraparound)
		diff := (recovered - original).Abs()
		if diff > Angle180 {
			diff = One - diff
		}
		// Allow ~2° tolerance
		tolerance := One.DivInt(180)
		if diff > tolerance {
			t.Errorf("Roundtrip failed: original=%.2f°, recovered=%.2f°",
				original.ToFloat()*360, recovered.ToFloat()*360)
		}
	}
}

func BenchmarkSin(b *testing.B) {
	angle := FromFloat(0.123)
	for i := 0; i < b.N; i++ {
		Sin(angle)
	}
}

func BenchmarkCos(b *testing.B) {
	angle := FromFloat(0.123)
	for i := 0; i < b.N; i++ {
		Cos(angle)
	}
}

func BenchmarkAtan2(b *testing.B) {
	x := FromFloat(3.5)
	y := FromFloat(2.1)
	for i := 0; i < b.N; i++ {
		Atan2(y, x)
	}
}

func BenchmarkMathSin(b *testing.B) {
	angle := 0.123 * 2 * math.Pi
	for i := 0; i < b.N; i++ {
		math.Sin(angle)
	}
}

func BenchmarkMathAtan2(b *testing.B) {
	x := 3.5
	y := 2.1
	for i := 0; i < b.N; i++ {
		math.Atan2(y, x)
	}
}
