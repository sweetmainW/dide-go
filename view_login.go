package main

import (
	"dide-go/internal/logo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// loginView 是登录页：校验 t_User 中的账号密码。
func (a *app) loginView() {
	ui.Column().Style(centerPage).Children(func() {
		ui.Column().Style(panel).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(44), s.Height(44), s.Radius(10)).
					Draw(func(p *ui.Painter, r ui.Rect) { logo.Draw(p, r, 10) })
				ui.Text("DIDE-GO").Style(title)
			})
			ui.Text("使用账号登录后查看项目列表").Style(hint)

			field("账号", func() {
				ui.TextInput(a.userName).
					Placeholder("请输入账号").
					OnChange(func() { a.loginErr.Set("") }).
					OnSubmit(func() { a.doLogin() }).
					Label("账号")
			})
			field("密码", func() {
				ui.TextInput(a.password).
					Password(true).
					Placeholder("请输入密码").
					OnChange(func() { a.loginErr.Set("") }).
					OnSubmit(func() { a.doLogin() }).
					Label("密码")
			})

			ui.Checkbox(a.remember, "记住账号密码")

			ui.Text(a.loginErr).Style(errText)

			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.PrimaryButton("登录").
					Disabled(func() bool { return a.loggingIn.Get() }).
					OnClick(func() { a.doLogin() })
				ui.Button("数据库设置").OnClick(func() { a.gotoSettings(pageLogin) })
			})
			ui.Show(a.loggingIn, func() { busyRow("正在登录…") })
		})
	})
}
