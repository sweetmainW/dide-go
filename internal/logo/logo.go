// Package logo 定义 DIDE-GO 的 D 字标志：几何、配色与绘制。
// 界面里的标志和 resources/icon.png 都由这套几何生成，保持一致。
package logo

// 标志配色：macOS 蓝的对角渐变。
const (
	Top    = "#3f9dff" // 渐变起点（左上）
	Bottom = "#0057d9" // 渐变终点（右下）
)

// Geometry 是大写 D 的几何：左侧竖笔画加右侧半圆环。
// 高 h 的 D 宽 0.75h、笔画粗 0.25h、右半圆外半径 0.5h。
type Geometry struct {
	X, Y, H float32
}

// W 是 D 的宽度。
func (g Geometry) W() float32 { return g.H * 0.75 }

// Stroke 是笔画粗细。
func (g Geometry) Stroke() float32 { return g.H * 0.25 }

// Radius 是右半圆的外半径。
func (g Geometry) Radius() float32 { return g.H * 0.5 }

// CX 是半圆圆心的 X，也是竖笔画的右边缘。
func (g Geometry) CX() float32 { return g.X + g.Stroke() }

// CY 是半圆圆心的 Y。
func (g Geometry) CY() float32 { return g.Y + g.H/2 }

// LeftRadius 是竖笔画左侧两角的圆角半径；右侧是与半圆相接的直角。
func (g Geometry) LeftRadius() float32 { return g.Stroke() * 0.2 }

// Centered 返回以 (cx, cy) 为中心、高 h 的 D。
func Centered(cx, cy, h float32) Geometry {
	g := Geometry{H: h}
	g.X = cx - g.W()/2
	g.Y = cy - h/2
	return g
}

// InD 报告点 (x, y) 是否落在 D 字内（图标生成器做超采样抗锯齿用）。
func (g Geometry) InD(x, y float64) bool {
	return g.inStem(x, y) || g.inBowl(x, y)
}

// inStem 是竖笔画：高 h、宽 stroke 的矩形，只圆左侧两角。
func (g Geometry) inStem(x, y float64) bool {
	x0, y0 := float64(g.X), float64(g.Y)
	w, h := float64(g.Stroke()), float64(g.H)
	if x < x0 || x > x0+w || y < y0 || y > y0+h {
		return false
	}
	if r := 0.2 * w; x < x0+r {
		// 左上/左下角：圆心 (x0+r, y0+r) 与 (x0+r, y0+h-r)。
		yc := y
		if y < y0+r {
			yc = y0 + r
		} else if y > y0+h-r {
			yc = y0 + h - r
		}
		dx, dy := x-(x0+r), y-yc
		if dx*dx+dy*dy > r*r {
			return false
		}
	}
	return true
}

// inBowl 是右半圆环：圆心 (CX, CY)、外半径 Radius、笔画厚 stroke 的
// 环取右半边（dx ≥ 0），左半边由竖笔画补全。
func (g Geometry) inBowl(x, y float64) bool {
	dx := x - float64(g.CX())
	if dx < 0 {
		return false
	}
	dy := y - float64(g.CY())
	d := dx*dx + dy*dy
	R := float64(g.Radius())
	t := float64(g.Stroke())
	return d <= R*R && d >= (R-t)*(R-t)
}
