package logo

import "testing"

func TestGeometry(t *testing.T) {
	g := Centered(512, 512, 560)
	if g.W() != 420 {
		t.Errorf("W = %v, want 420", g.W())
	}
	if g.Stroke() != 140 || g.Radius() != 280 {
		t.Errorf("Stroke = %v, Radius = %v", g.Stroke(), g.Radius())
	}
	if g.X != 302 || g.Y != 232 {
		t.Errorf("X = %v, Y = %v, want 302/232", g.X, g.Y)
	}
	if g.CX() != 442 || g.CY() != 512 {
		t.Errorf("CX = %v, CY = %v, want 442/512", g.CX(), g.CY())
	}
}

func TestInD(t *testing.T) {
	g := Centered(512, 512, 560)
	cases := []struct {
		name string
		x, y float64
		want bool
	}{
		{"竖笔画中部", float64(g.X + g.Stroke()/2), 512, true},
		{"竖笔画左上圆角内", float64(g.X) + 2, float64(g.Y) + 2, false}, // 角外
		{"竖笔画左上角内侧", float64(g.X) + 40, float64(g.Y) + 40, true},
		{"半圆环右端", float64(g.CX() + g.Radius() - g.Stroke()/2), 512, true},
		{"半圆环上端", float64(g.CX()), float64(g.Y) + float64(g.Stroke())/2, true},
		{"字怀内孔", float64(g.CX()) + 70, 512, false},
		{"字怀上部", float64(g.CX()) + 40, float64(g.Y) + 150, false},
		{"右半圆外", float64(g.CX()+g.Radius()) + 4, 512, false},
		{"图形外", 0, 0, false},
	}
	for _, c := range cases {
		if got := g.InD(c.x, c.y); got != c.want {
			t.Errorf("InD(%s: %v,%v) = %v, want %v", c.name, c.x, c.y, got, c.want)
		}
	}
}
