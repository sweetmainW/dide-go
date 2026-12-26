package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// settingsView 是数据库配置页：首次使用时必填，之后也可以随时修改。
func (a *app) settingsView() {
	formPage(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("数据库配置").Style(title)
			ui.Spacer()
			// 已有配置时才允许返回（首次配置没有可去的页面）。
			ui.Show(a.hasConfig, func() {
				ui.Button("返回").
					Disabled(a.cfgBusy).
					OnClick(func() { a.page.Set(a.settingsReturn.Peek()) })
			})
		})
		ui.Text("配置数据库连接，保存后加密存储在本地，后续可以随时修改。").Style(hint)

		field("数据库地址", func() {
			ui.TextInput(a.cfgHost).
				Placeholder("例如 192.168.1.10:3306").
				OnChange(func() { a.cfgErr.Set(""); a.cfgOk.Set("") }).
				OnSubmit(func() { a.saveConfig() }).
				Label("数据库地址")
		})
		field("数据库名", func() {
			ui.TextInput(a.cfgDatabase).
				Placeholder("例如 dide").
				OnChange(func() { a.cfgErr.Set(""); a.cfgOk.Set("") }).
				OnSubmit(func() { a.saveConfig() }).
				Label("数据库名")
		})
		field("账号", func() {
			ui.TextInput(a.cfgUser).
				Placeholder("数据库登录账号").
				OnChange(func() { a.cfgErr.Set(""); a.cfgOk.Set("") }).
				OnSubmit(func() { a.saveConfig() }).
				Label("账号")
		})
		field("密码", func() {
			ui.TextInput(a.cfgPassword).
				Password(true).
				Placeholder("数据库密码").
				OnChange(func() { a.cfgErr.Set(""); a.cfgOk.Set("") }).
				OnSubmit(func() { a.saveConfig() }).
				Label("密码")
		})

		ui.Show(func() bool { return a.cfgErr.Get() != "" }, func() {
			ui.Text(a.cfgErr).Style(errText)
		})
		ui.Show(func() bool { return a.cfgOk.Get() != "" }, func() {
			ui.Text(a.cfgOk).Style(okText)
		})

		ui.Row().Style(formActions).Children(func() {
			ui.Button("测试连接").Disabled(a.cfgBusy).OnClick(func() { a.testConnection() })
			ui.PrimaryButton("保存并继续").Style(formPrimary).Disabled(a.cfgBusy).OnClick(func() { a.saveConfig() })
		})
		ui.Show(a.cfgBusy, func() { busyRow("处理中…") })
	})
}
