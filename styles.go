package main

import (
	"dide-go/internal/logo"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 共享样式：设置页与登录页的居中布局、面板和文字。
var (
	// centerPage 让面板在窗口中水平垂直居中。
	centerPage = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center),
		s.Padding(44, 24, 24),
	)

	// 单线边框和嵌在边框上的应用名，仿终端的欢迎框。
	panel = s.Of(
		s.Width(s.Fill), s.MaxWidth(464), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(s.Palette.Accent),
		s.Radius(8), s.Padding(32, 28, 26), s.Gap(14),
	)
	panelBrand = s.Of(
		s.Position(s.Absolute), s.Left(20), s.Top(-13),
		s.Height(26), s.Padding(0, 8), s.Gap(8), s.Align(s.Center),
		s.Background(s.Palette.Background), s.TextColor(s.Palette.Accent),
		s.FontSize(16), s.FontWeight(s.Bold),
	)

	title       = s.Of(s.FontSize(21), s.FontWeight(s.Semibold))
	appTitle    = s.Of(s.FontSize(19), s.FontWeight(s.Semibold))
	hint        = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	formLabel   = s.Of(s.FontSize(13), s.FontWeight(s.Medium))
	formActions = s.Of(s.Width(s.Fill), s.Gap(10), s.Margin(6, 0, 0, 0), s.Align(s.Stretch))
	formPrimary = s.Of(s.Grow(1), s.MinHeight(36), s.FontWeight(s.Semibold))
	errText     = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	okText      = s.Of(s.FontSize(13), s.TextColor(s.Palette.Success))
	spinnerRow  = s.Of(s.Gap(8), s.Align(s.Center))
)

func formPage(content func()) {
	ui.ScrollView().Style(centerPage).Children(func() {
		ui.Column().Style(panel).Children(func() {
			ui.Row().Style(panelBrand).Children(func() {
				logo.Mark(20)
				ui.Text("DIDE-GO")
			})
			ui.Box().Style(s.Position(s.Absolute), s.Right(22), s.Top(-37),
				s.Width(156), s.Height(36)).Draw(drawHorizon)
			content()
		})
	})
}
