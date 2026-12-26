package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MyGo 按字形从左到右回退，英文和数字使用等宽字体，汉字使用简体中文黑体。
const appFont = "JetBrains Mono, Cascadia Mono, Menlo, Consolas, DejaVu Sans Mono, monospace, " +
	"Noto Sans SC, Noto Sans CJK SC, Source Han Sans SC, PingFang SC, Microsoft YaHei UI"

// 浅色采用暖纸色，深色采用炭灰色。陶土橙随底色调整明度，兼顾按钮与文字。
func appThemes() (light, dark *ui.Theme) {
	light = ui.LightTheme().WithAccent(s.Hex("#b64f2c"))
	light.Background = s.Hex("#f8f7f2")
	light.Surface = s.Hex("#fffefb")
	light.SurfaceHover = s.Hex("#f1ede4")
	light.SurfacePressed = s.Hex("#e8e2d7")
	light.Border = s.Hex("#d8d3c8")
	light.Text = s.Hex("#302e29")
	light.TextMuted = s.Hex("#69645b")
	light.Danger = s.Hex("#b5333c")
	light.Warning = s.Hex("#8b590f")
	light.Success = s.Hex("#347054")

	dark = ui.DarkTheme().WithAccent(s.Hex("#ef936c"))
	dark.Background = s.Hex("#1f1f1d")
	dark.Surface = s.Hex("#292926")
	dark.SurfaceHover = s.Hex("#363530")
	dark.SurfacePressed = s.Hex("#414039")
	dark.Border = s.Hex("#4c4a43")
	dark.Text = s.Hex("#f3f0e8")
	dark.TextMuted = s.Hex("#bcb8ae")
	dark.Danger = s.Hex("#ff948e")
	dark.Warning = s.Hex("#e4b36a")
	dark.Success = s.Hex("#8cca9d")

	for _, t := range []*ui.Theme{light, dark} {
		t.Font = appFont
		t.Radius = 4
		t.InactiveAccent = t.TextMuted
		t.Scrollbar = t.TextMuted.Alpha(0.55)
	}
	return light, dark
}

// 每个窗口跟随系统外观、缩放和高对比度，但保留应用强调色。
func applyTheme() {
	light, dark := appThemes()
	c := ui.Current()
	ui.Effect(func() {
		p := c.Preferences()
		p.Accent = s.Color{}
		c.SetThemes(light.WithPreferences(p), dark.WithPreferences(p))
	})
}
