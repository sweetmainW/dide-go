package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 主题色：macOS 系统蓝（浅色外观 #007aff，深色外观 #0a84ff）。
const (
	macBlueLight = "#007aff"
	macBlueDark  = "#0a84ff"
)

// appThemes 返回本应用的浅色与深色主题：在默认主题之上换成
// macOS 风格的窗口底色、白卡片和苹果语义色，圆角统一为 8。
func appThemes() (light, dark *ui.Theme) {
	light = ui.LightTheme()
	light.Background = s.Hex("#f5f5f7") // 浅灰窗口底色，白卡片浮在上面
	light.Surface = s.Hex("#ffffff")
	light.SurfaceHover = s.Hex("#eeeef1")
	light.SurfacePressed = s.Hex("#e3e3e8")
	light.Border = s.Hex("#dcdde2")
	light.Text = s.Hex("#1d1d1f")
	light.TextMuted = s.Hex("#6e6e73")
	light.Danger = s.Hex("#d70015")
	light.Warning = s.Hex("#b45309")
	light.Success = s.Hex("#248a3d")
	light.Radius = 8

	dark = ui.DarkTheme()
	dark.Background = s.Hex("#1c1c1e")
	dark.Surface = s.Hex("#2c2c2e")
	dark.SurfaceHover = s.Hex("#3a3a3c")
	dark.SurfacePressed = s.Hex("#48484a")
	dark.Border = s.Hex("#48484a")
	dark.Text = s.Hex("#f5f5f7")
	dark.TextMuted = s.Hex("#98989d")
	dark.Danger = s.Hex("#ff453a")
	dark.Warning = s.Hex("#ff9f0a")
	dark.Success = s.Hex("#30d158")
	dark.Radius = 8
	return light, dark
}

// applyTheme 把本应用的主题装到窗口上：跟随系统的深浅外观与辅助功能
// 设置（文字缩放、高对比度），强调色固定为 macOS 蓝。
// 在 view 构建时调用一次，偏好变化时 effect 会重跑。
func applyTheme() {
	light, dark := appThemes()
	c := ui.Current()
	ui.Effect(func() {
		p := c.Preferences()
		// WithPreferences 跟随系统设置，再用 WithAccent 定回 macOS 蓝，
		// 顺带算好它的 hover/pressed 深浅与选区、聚焦环颜色。
		c.SetThemes(
			light.WithPreferences(p).WithAccent(s.Hex(macBlueLight)),
			dark.WithPreferences(p).WithAccent(s.Hex(macBlueDark)),
		)
	})
}
