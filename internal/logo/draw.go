package logo

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mark 在窗口标题或表单的题签中显示 D 字标志。
func Mark(size float32) {
	radius := size / 6
	ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(radius)).
		Draw(func(p *ui.Painter, r ui.Rect) { Draw(p, r, radius) })
}

// Draw 在盒子 r 里画完整的标志：陶土橙渐变方块加白色 D 字，
// radius 是方块的圆角。
func Draw(p *ui.Painter, r ui.Rect, radius float32) {
	p.FillGradient(r, ui.LinearGradient{
		From: s.Hex(Top), To: s.Hex(Bottom), Angle: 135,
	}, radius)
	g := Centered(r.X+r.W/2, r.Y+r.H/2, r.H*0.56)
	DrawD(p, g, s.Hex("#ffffff"))
}

// DrawD 用颜色 c 画出几何为 g 的 D：先竖笔画，再裁出右半圆环，
// 环向左多裁 0.5 笔画压住接缝，看不出拼接。
func DrawD(p *ui.Painter, g Geometry, c s.Color) {
	t := g.Stroke()
	// 竖笔画：左侧圆角、右侧直角。
	p.FillRadii(
		ui.Rect{X: g.X, Y: g.Y, W: t, H: g.H},
		[4]float32{g.LeftRadius(), 0, 0, g.LeftRadius()},
		c,
	)
	// 右半圆环：外圆减内圆（EvenOdd 成环），裁掉左半边。
	r := g.Radius()
	var ring ui.Path
	ring.Circle(g.CX(), g.CY(), r).Circle(g.CX(), g.CY(), r-t).FillRule(ui.EvenOdd)
	p.Clip(ui.Rect{
		X: g.CX() - t*0.5, Y: g.Y - 1,
		W: r + t*0.5 + 1, H: g.H + 2,
	}, 0, func() {
		p.FillPath(&ring, c)
	})
}
