package fixed

import "testing"

func TestVec2Add(t *testing.T) {
	a := Vec2FromInt(3, 4)
	b := Vec2FromInt(1, 2)
	result := a.Add(b)
	if result.X != FromInt(4) || result.Y != FromInt(6) {
		t.Errorf("expected (4, 6), got (%v, %v)", result.X.ToFloat(), result.Y.ToFloat())
	}
}

func TestVec2Sub(t *testing.T) {
	a := Vec2FromInt(3, 4)
	b := Vec2FromInt(1, 2)
	result := a.Sub(b)
	if result.X != FromInt(2) || result.Y != FromInt(2) {
		t.Errorf("expected (2, 2), got (%v, %v)", result.X.ToFloat(), result.Y.ToFloat())
	}
}

func TestVec2Dot(t *testing.T) {
	a := Vec2FromInt(3, 4)
	b := Vec2FromInt(2, 1)
	result := a.Dot(b)
	expected := FromInt(10) // 3*2 + 4*1 = 10
	if result != expected {
		t.Errorf("expected 10, got %v", result.ToFloat())
	}
}

func TestVec2Len(t *testing.T) {
	v := Vec2FromInt(3, 4)
	result := v.Len()
	expected := FromInt(5) // 3-4-5 triangle
	diff := (result - expected).Abs()
	if diff > FromFloat(0.01) {
		t.Errorf("expected 5, got %v", result.ToFloat())
	}
}

func TestVec2Normalized(t *testing.T) {
	v := Vec2FromInt(3, 4)
	n := v.Normalized()
	len := n.Len()
	diff := (len - One).Abs()
	if diff > FromFloat(0.01) {
		t.Errorf("normalized length should be 1, got %v", len.ToFloat())
	}
}

func TestVec2Dist(t *testing.T) {
	a := Vec2FromInt(0, 0)
	b := Vec2FromInt(3, 4)
	result := a.Dist(b)
	expected := FromInt(5)
	diff := (result - expected).Abs()
	if diff > FromFloat(0.01) {
		t.Errorf("expected 5, got %v", result.ToFloat())
	}
}

func TestVec2Angle(t *testing.T) {
	tests := []struct {
		name     string
		v        Vec2
		expected float32 // degrees
	}{
		{"right", Vec2{One, Zero}, 0},
		{"up", Vec2{Zero, One}, 90},
		{"left", Vec2{One.Neg(), Zero}, 180},
		{"down", Vec2{Zero, One.Neg()}, 270},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.v.Angle().ToFloat() * 360
			diff := result - tc.expected
			if diff < 0 {
				diff = -diff
			}
			if diff > 180 {
				diff = 360 - diff
			}
			if diff > 2 {
				t.Errorf("expected %v°, got %v°", tc.expected, result)
			}
		})
	}
}

func TestVec2Rotated(t *testing.T) {
	v := Vec2{One, Zero} // pointing right
	rotated := v.Rotated(Angle90) // rotate 90° CCW

	// Should now be pointing up (0, 1)
	if rotated.X.Abs() > FromFloat(0.02) {
		t.Errorf("expected X near 0, got %v", rotated.X.ToFloat())
	}
	diff := (rotated.Y - One).Abs()
	if diff > FromFloat(0.02) {
		t.Errorf("expected Y near 1, got %v", rotated.Y.ToFloat())
	}
}

func TestVec3Cross(t *testing.T) {
	// X cross Y = Z
	x := Vec3{One, Zero, Zero}
	y := Vec3{Zero, One, Zero}
	z := x.Cross(y)

	if z.X != Zero || z.Y != Zero || z.Z != One {
		t.Errorf("expected (0, 0, 1), got (%v, %v, %v)", z.X.ToFloat(), z.Y.ToFloat(), z.Z.ToFloat())
	}
}

func TestVec3Len(t *testing.T) {
	v := Vec3FromInt(2, 3, 6)
	result := v.Len()
	expected := FromInt(7) // sqrt(4+9+36) = 7
	diff := (result - expected).Abs()
	if diff > FromFloat(0.01) {
		t.Errorf("expected 7, got %v", result.ToFloat())
	}
}

func TestVec3Normalized(t *testing.T) {
	v := Vec3FromInt(2, 3, 6)
	n := v.Normalized()
	len := n.Len()
	diff := (len - One).Abs()
	if diff > FromFloat(0.01) {
		t.Errorf("normalized length should be 1, got %v", len.ToFloat())
	}
}

func TestVec2Lerp(t *testing.T) {
	a := Vec2FromInt(0, 0)
	b := Vec2FromInt(10, 20)
	mid := a.Lerp(b, Half)

	if mid.X != FromInt(5) || mid.Y != FromInt(10) {
		t.Errorf("expected (5, 10), got (%v, %v)", mid.X.ToFloat(), mid.Y.ToFloat())
	}
}

func BenchmarkVec2Normalized(b *testing.B) {
	v := Vec2FromFloat(3.5, 4.2)
	for i := 0; i < b.N; i++ {
		v.Normalized()
	}
}

func BenchmarkVec2Rotated(b *testing.B) {
	v := Vec2FromFloat(3.5, 4.2)
	angle := FromFloat(0.123)
	for i := 0; i < b.N; i++ {
		v.Rotated(angle)
	}
}

func BenchmarkVec3Cross(b *testing.B) {
	a := Vec3FromFloat(1.5, 2.5, 3.5)
	c := Vec3FromFloat(4.5, 5.5, 6.5)
	for i := 0; i < b.N; i++ {
		a.Cross(c)
	}
}
