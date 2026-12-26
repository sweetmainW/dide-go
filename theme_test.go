package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemeFollowsPreferences(t *testing.T) {
	var current *ui.Theme
	tt := ui.NewTester(func() {
		applyTheme()
		c := ui.Current()
		ui.Effect(func() { current = c.Theme() })
	}, 860, 560)

	light, dark := appThemes()
	for _, base := range []*ui.Theme{light, dark} {
		tt.SetDark(base.Dark)
		tt.SetPreferences(ui.Preferences{
			Accent: s.Hex("#4267ce"), HighContrast: true, TextScale: 1.5,
		})
		if current.Dark != base.Dark || current.Accent != base.Accent || current.Font != appFont {
			t.Errorf("切换系统外观后主题不符：dark=%v，强调色=%v，字体=%q", current.Dark, current.Accent, current.Font)
		}
		if current.FontSize != base.FontSize*1.5 || current.Focus.A != 255 || current.Border == base.Border {
			t.Error("未应用文字缩放或高对比度设置")
		}
		tt.SetPreferences(ui.Preferences{})
		if current.FontSize != base.FontSize || current.Focus != base.Focus || current.Border != base.Border {
			t.Error("关闭辅助功能后未恢复主题")
		}
	}
	if len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Errorf("主题未正确跟踪系统偏好：%v %v", tt.Untracked(), tt.StaticEffects())
	}
}

func TestSettingsWithLargeText(t *testing.T) {
	a := newApp()
	a.hasConfig.Set(true)
	a.cfgErr.Set("请输入数据库地址")
	tt := ui.NewTesterWith(a.view, 860, 560, ui.TesterOptions{
		Preferences: ui.Preferences{TextScale: 1.5},
	})
	tt.Scroll(ui.Point{X: 430, Y: 200}, 0, 560)
	if r, ok := tt.Find("保存并继续"); !ok || r.Y < 0 || r.Y+r.H > 560 {
		t.Fatalf("放大文字后无法完整显示保存按钮：%v", r)
	}
	if err := tt.Click("保存并继续"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("请填写数据库地址") {
		t.Error("应在表单内显示必填提示")
	}
}
