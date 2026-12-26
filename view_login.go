package main

import "github.com/egoist/mygo/ui"

// loginView 是登录页：校验 t_User 中的账号密码。
func (a *app) loginView() {
	formPage(func() {
		ui.Text("账号登录").Style(title)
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

		ui.Show(func() bool { return a.loginErr.Get() != "" }, func() {
			ui.Text(a.loginErr).Style(errText)
		})

		ui.Row().Style(formActions).Children(func() {
			ui.PrimaryButton("登录").Style(formPrimary).
				Disabled(func() bool { return a.loggingIn.Get() }).
				OnClick(func() { a.doLogin() })
			ui.Button("数据库设置").OnClick(func() { a.gotoSettings(pageLogin) })
		})
		ui.Show(a.loggingIn, func() { busyRow("正在登录…") })
	})
}
