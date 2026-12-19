package main

import s "github.com/egoist/mygo/style"

// 共享样式：设置页与登录页的居中布局、面板和文字。
var (
	// centerPage 让面板在窗口中水平垂直居中。
	centerPage = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center),
		s.Padding(24), s.Gap(16),
	)

	// panel 是设置/登录的卡片。
	panel = s.Of(
		s.Width(s.Fill), s.MaxWidth(460),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(12), s.Padding(28), s.Gap(14),
	)

	title      = s.Of(s.FontSize(22), s.FontWeight(s.Bold))
	appTitle   = s.Of(s.FontSize(20), s.FontWeight(s.Bold))
	hint       = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	formLabel  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	errText    = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	okText     = s.Of(s.FontSize(13), s.TextColor(s.Palette.Success))
	input      = s.Of(s.Width(s.Fill))
	spinnerRow = s.Of(s.Gap(8), s.Align(s.Center))
)
