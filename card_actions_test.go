package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 卡片底部的模型/枚举 两个按钮应并排出现，且都在卡片范围内。
func TestProjectCardActions(t *testing.T) {
	a := newApp()
	a.page.Set(pageProjects)
	a.user.Set(&User{ID: 1, Name: "张三", UserName: "zhangsan"})
	a.setStore(&fakeStore{projects: []Project{
		{ID: 1, Name: "Alpha", Code: "AL-003", CreateTime: 1700000000000, LastTime: 1700000001000},
	}})

	tt := ui.NewTester(a.view, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("Alpha") }) {
		t.Fatalf("项目未加载: %v", tt.Texts())
	}
	tt.Frame()

	model, ok1 := tt.Find("模型")
	enum, ok2 := tt.Find("枚举")
	if !ok1 || !ok2 {
		t.Fatalf("缺少卡片按钮: 模型=%v 枚举=%v texts=%v", ok1, ok2, tt.Texts())
	}
	if model.W <= 0 || enum.W <= 0 {
		t.Errorf("按钮宽度异常: 模型=%.0f 枚举=%.0f", model.W, enum.W)
	}
	// 水平并排：同一行（y 基本相同），x 不重叠。
	if abs(model.Y-enum.Y) > 4 {
		t.Errorf("两个按钮应在同一行: 模型.Y=%.0f 枚举.Y=%.0f", model.Y, enum.Y)
	}
	if model.X < enum.X {
		if model.X+model.W > enum.X+1 {
			t.Errorf("按钮重叠: 模型=[%.0f,%.0f] 枚举=[%.0f,%.0f]", model.X, model.X+model.W, enum.X, enum.X+enum.W)
		}
	} else if enum.X+enum.W > model.X+1 {
		t.Errorf("按钮重叠: 模型=[%.0f,%.0f] 枚举=[%.0f,%.0f]", model.X, model.X+model.W, enum.X, enum.X+enum.W)
	}
	// 按钮应在卡片（名称所在卡片）范围内：底部。
	card, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("找不到卡片")
	}
	if model.Y+model.H > card.Y+card.H+4 {
		t.Errorf("按钮超出卡片: 按钮底=%.0f 卡片底=%.0f", model.Y+model.H, card.Y+card.H)
	}
	// 按钮在卡片内容的下半部分（"底部"）。
	if model.Y < card.Y+card.H/2 {
		t.Errorf("按钮应在卡片下半部分: 按钮顶=%.0f 卡片顶=%.0f 卡片高=%.0f", model.Y, card.Y, card.H)
	}
	t.Logf("模型=%v 枚举=%v 卡片=%v", model, enum, card)
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
