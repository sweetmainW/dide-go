package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drawBackground 在窗口最底层画一点简约的几何装饰，全部用主题色现场绘制
// （不使用图片资源），浅色与深色主题下都协调：
//   - 右上角与左下角：各一组探出窗口边缘的同心圆环，环上点缀一个小圆点；
//   - 中部偏右：三个渐隐的小圆点连成一条斜线。
func drawBackground(p *ui.Painter, r ui.Rect) {
	accent := s.Palette.Accent

	// 右上角的同心圆环。
	cx, cy := r.X+r.W-140, r.Y+64
	var outer, inner ui.Path
	outer.Circle(cx, cy, 200)
	inner.Circle(cx, cy, 132)
	p.StrokePath(&outer, 1.5, accent.Alpha(0.18))
	p.StrokePath(&inner, 1.5, accent.Alpha(0.11))

	// 环上的小圆点。
	var dot ui.Path
	dot.Circle(cx-132, cy, 5)
	p.FillPath(&dot, accent.Alpha(0.4))

	// 左下角：与右上角呼应的同心圆环，同样探出窗口边缘。
	bx, by := r.X+70, r.Y+r.H-30
	var outer2, inner2 ui.Path
	outer2.Circle(bx, by, 180)
	inner2.Circle(bx, by, 116)
	p.StrokePath(&outer2, 1.5, accent.Alpha(0.18))
	p.StrokePath(&inner2, 1.5, accent.Alpha(0.11))

	// 环上的小圆点。
	var dot2 ui.Path
	dot2.Circle(bx+116, by, 5)
	p.FillPath(&dot2, accent.Alpha(0.4))

	// 中部偏右的三个渐隐小圆点。
	for i, a := range []float32{0.30, 0.20, 0.12} {
		var d ui.Path
		d.Circle(r.X+r.W-330+float32(i)*34, r.Y+r.H-150+float32(i)*34, 4)
		p.FillPath(&d, accent.Alpha(a))
	}
}
