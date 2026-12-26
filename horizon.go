package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drawHorizon 在登录、配置面板的上沿画一小段像素风日落。每格 3 DIP。
func drawHorizon(p *ui.Painter, r ui.Rect) {
	block := func(x, y, w, h int, c s.Color) {
		p.Fill(ui.Rect{X: r.X + float32(x*3), Y: r.Y + float32(y*3),
			W: float32(w * 3), H: float32(h * 3)}, c, 0)
	}
	accent := s.Palette.Accent
	// 太阳与两片云。
	for y, half := range []int{2, 4, 5, 5, 6, 6, 6, 6, 5, 5, 4, 2} {
		block(31-half, y, 2*half, 1, accent.Alpha(0.85))
	}
	cloud := s.Palette.TextMuted.Alpha(0.34)
	block(11, 2, 4, 1, cloud)
	block(9, 3, 9, 1, cloud)
	block(6, 4, 14, 1, cloud)
	block(43, 4, 4, 1, cloud)
	block(40, 5, 10, 1, cloud)
	// 相邻的阶梯山脊，以面板上边框为地平线。
	for i, h := range []int{1, 2, 3, 3, 4, 5, 4, 4, 3, 2, 2, 1, 1, 2, 3, 4, 5, 5, 6, 5, 4, 3, 3, 2, 1, 1} {
		block(2*i, 12-h, 2, h, s.Palette.Background)
		block(2*i, 12-h, 2, h, accent.Alpha(0.38))
	}
}
