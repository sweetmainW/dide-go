package main

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestEnumAttrWindowTitle(t *testing.T) {
	p := Project{Name: "商城项目"}
	if got, want := enumAttrWindowTitle(p, Enum{Name: "订单状态", Code: "OrderStatus"}), "商城项目_订单状态(OrderStatus)"; got != want {
		t.Errorf("enumAttrWindowTitle = %q, want %q", got, want)
	}
	// 枚举没有编码时不显示括号部分，与模型属性窗口一致。
	if got, want := enumAttrWindowTitle(p, Enum{Name: "订单状态"}), "商城项目_订单状态"; got != want {
		t.Errorf("enumAttrWindowTitle(无编码) = %q, want %q", got, want)
	}
}

// TestCSSColor 验证颜色解析：CSS 颜色名、HEX、省略 # 的 HEX 都能识别，其余返回 false。
func TestCSSColor(t *testing.T) {
	cases := []struct {
		value string
		want  s.Color
		ok    bool
	}{
		{"yellow", s.RGB(255, 255, 0), true},
		{"Yellow", s.RGB(255, 255, 0), true},
		{" red ", s.RGB(255, 0, 0), true},
		{"#ffcc00", s.RGB(255, 204, 0), true},
		{"#f00", s.RGB(255, 0, 0), true},
		{"ffcc00", s.RGB(255, 204, 0), true},
		{"#xyz", s.Color{}, false},
		{"notacolor", s.Color{}, false},
		{"", s.Color{}, false},
	}
	for _, c := range cases {
		got, ok := cssColor(c.value)
		if ok != c.ok {
			t.Errorf("cssColor(%q) ok = %v, want %v", c.value, ok, c.ok)
			continue
		}
		if ok && got != c.want {
			t.Errorf("cssColor(%q) = %+v, want %+v", c.value, got, c.want)
		}
	}
}

func TestFilterEnumAttrs(t *testing.T) {
	attrs := []EnumAttr{
		{ID: 3, Name: "待支付", Code: "waitPay"},
		{ID: 2, Name: "已支付", Code: "paid"},
		{ID: 1, Name: "已取消", Code: "canceled"},
	}
	if got := filterEnumAttrs(attrs, "PAY"); len(got) != 1 || got[0].ID != 3 {
		t.Errorf("filterEnumAttrs(PAY) 应按代码忽略大小写命中 waitPay: %+v", got)
	}
	if got := filterEnumAttrs(attrs, "取消"); len(got) != 1 || got[0].ID != 1 {
		t.Errorf("filterEnumAttrs(取消) = %+v", got)
	}
	if got := filterEnumAttrs(attrs, ""); len(got) != 3 {
		t.Errorf("filterEnumAttrs(空) = %+v", got)
	}
}

// TestEnumAttrsView 直接渲染枚举属性窗口的内容视图：加载、字段、顺序与搜索，且没有索引条。
func TestEnumAttrsView(t *testing.T) {
	fs := &fakeStore{enumAttrs: []EnumAttr{
		{ID: 30, Name: "待支付", Code: "waitPay", SortNo: "1", ColorValue: "yellow", CreateTime: 1700000000000, LastTime: 1700000002000},
		{ID: 20, Name: "已支付", Code: "paid", SortNo: "2", ColorValue: "#ffcc00", CreateTime: 1700000001000, LastTime: 1700000003000},
		{ID: 10, Name: "已取消", Code: ""},
	}}
	a := newApp()
	p := Project{ID: 77, Name: "数据中台", Code: "DW-77"}
	e := Enum{ID: 301, Name: "订单状态", Code: "OrderStatus"}
	a.setStore(fs)

	tt := ui.NewTester(func() { a.enumAttrsView(p, e) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("待支付") }) {
		t.Fatalf("枚举属性未加载: %v", tt.Texts())
	}
	tt.Frame()

	// 查询必须带上当前枚举 ID。
	if fs.enumAttrsID != 301 {
		t.Errorf("EnumAttrs 查询 dwEnum = %d, want 301", fs.enumAttrsID)
	}

	texts := tt.Texts()
	join := strings.Join(texts, "|")
	for _, want := range []string{
		"数据中台_订单状态(OrderStatus)", // 窗口内顶部标题（OS 窗口标题由 enumAttrWindowTitle 单独保证）
		"待支付", "已支付", "已取消",
		"waitPay", "paid",
		"排序号 1", "排序号 2",
		"yellow", "#ffcc00",
		"创建 " + formatTime(1700000000000),
		"修改 " + formatTime(1700000002000),
		"无编码", // 空代码显示占位文案
	} {
		if !strings.Contains(join, want) {
			t.Errorf("缺少 %q: %v", want, texts)
		}
	}

	// 顺序与 store 返回一致（SQL 已按 id desc 排序）。
	i, j, k := slices.Index(texts, "待支付"), slices.Index(texts, "已支付"), slices.Index(texts, "已取消")
	if !(i >= 0 && i < j && j < k) {
		t.Errorf("枚举属性卡片顺序异常: 待支付=%d 已支付=%d 已取消=%d, texts=%v", i, j, k, texts)
	}
	// 枚举属性页不需要索引：不应出现两排索引的行标签与无障碍名称。
	for _, unwanted := range []string{"名称索引 全部", "编码索引 全部", "名称索引 D", "编码索引 W"} {
		if slices.Contains(texts, unwanted) {
			t.Errorf("枚举属性页不应有索引 %q: %v", unwanted, texts)
		}
	}
	// 卡片应有正常宽度（与模型卡片同一套宫格尺寸）。
	if rect, ok := tt.Find("待支付"); !ok {
		t.Error("找不到枚举属性卡片")
	} else if rect.W < 250 {
		t.Errorf("枚举属性卡片宽度异常塌陷: %.0f DIP", rect.W)
	}

	// 搜索：按名称过滤。
	if err := tt.Click("搜索枚举属性"); err != nil {
		t.Fatal(err)
	}
	tt.Type("已支付")
	if !runFrames(t, tt, func() bool { return !tt.HasText("待支付") && !tt.HasText("已取消") }) {
		t.Fatalf("搜索“已支付”后应只保留已支付: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("已支付") {
		t.Errorf("搜索“已支付”后应保留已支付: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

// TestEnumAttrsViewEmpty 验证空数据显示“暂无枚举属性”。
func TestEnumAttrsViewEmpty(t *testing.T) {
	a := newApp()
	a.setStore(&fakeStore{})

	tt := ui.NewTester(func() {
		a.enumAttrsView(Project{ID: 1, Name: "空项目"}, Enum{ID: 1, Name: "空枚举"})
	}, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("暂无枚举属性") }) {
		t.Fatalf("空数据应显示暂无枚举属性: %v", tt.Texts())
	}
}

// TestEnumAttrsDoubleClickCopies 验证枚举属性页的标题、属性名称、代码与颜色可双击复制，
// 单击不复制，占位文案“无编码”不是真实数据也不复制。
func TestEnumAttrsDoubleClickCopies(t *testing.T) {
	a := newApp()
	a.setStore(&fakeStore{enumAttrs: []EnumAttr{
		{ID: 30, Name: "待支付", Code: "waitPay", SortNo: "1", ColorValue: "yellow"},
		{ID: 20, Name: "已取消", Code: "", SortNo: "2", ColorValue: ""},
	}})
	p := Project{ID: 77, Name: "数据中台"}
	e := Enum{ID: 301, Name: "订单状态", Code: "OrderStatus"}
	tt := ui.NewTester(func() { a.enumAttrsView(p, e) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("待支付") }) {
		t.Fatalf("枚举属性未加载: %v", tt.Texts())
	}

	// 双击：先在同一位置单击一次（不应复制），再按下第二次；
	// MyGo 按平台语义把连续同一目标的第二次按下计为 Clicks=2。
	doubleClick := func(p ui.Point, want string) {
		t.Helper()
		tt.ClickAt(p)
		if got := tt.Clipboard(); got == want {
			t.Fatalf("单击 %v 不应复制 %q", p, want)
		}
		tt.PressButton(p, 0, 2)
		tt.ReleaseButton(p, 0)
		tt.Frame()
		if got := tt.Clipboard(); got != want {
			t.Fatalf("双击 %v 应复制 %q，实际 %q", p, want, got)
		}
		if tip := "已复制：" + want; !tt.HasText(tip) {
			t.Fatalf("双击 %v 后应显示提示 %q: %v", p, tip, tt.Texts())
		}
	}

	tt.SetClipboard("sentinel")

	// 标题：窗口内顶部标题。
	title, ok := tt.Find("数据中台_订单状态(OrderStatus)")
	if !ok {
		t.Fatal("找不到标题")
	}
	doubleClick(title.Center(), "数据中台_订单状态(OrderStatus)")

	// 名称：宫格把整张卡片标注为属性名，Find 拿到的是卡片矩形，
	// 按卡片内边距（18）取名称行。
	card, ok := tt.Find("待支付")
	if !ok || card.H < 100 {
		t.Fatalf("应找到枚举属性卡片，实际 %+v", card)
	}
	doubleClick(ui.Point{X: card.X + 30, Y: card.Y + 30}, "待支付")

	// 代码。
	code, ok := tt.Find("waitPay")
	if !ok {
		t.Fatal("找不到代码文本")
	}
	doubleClick(code.Center(), "waitPay")

	// 颜色：复制原始颜色值。
	color, ok := tt.Find("yellow")
	if !ok {
		t.Fatal("找不到颜色文本")
	}
	doubleClick(color.Center(), "yellow")

	// 空代码的占位文案不是真实数据，双击不复制。
	placeholder, ok := tt.Find("无编码")
	if !ok {
		t.Fatal("找不到“无编码”占位文案")
	}
	tt.SetClipboard("sentinel")
	tt.ClickAt(placeholder.Center())
	tt.PressButton(placeholder.Center(), 0, 2)
	tt.ReleaseButton(placeholder.Center(), 0)
	tt.Frame()
	if got := tt.Clipboard(); got != "sentinel" {
		t.Errorf("空代码的占位文案不应被复制，剪贴板为 %q", got)
	}
}

// TestEnumCardClickOpensAttrsWindow 验证点击枚举卡片用所属项目与枚举触发 openEnumAttrs
// （测试中替换为记录回调，避免创建真实原生窗口）。
func TestEnumCardClickOpensAttrsWindow(t *testing.T) {
	e := Enum{ID: 301, Name: "订单状态", Code: "OrderStatus"}
	a := newApp()
	a.setStore(&fakeStore{enums: []Enum{e}})

	var (
		opened  bool
		gotProj Project
		gotEnum Enum
	)
	a.openEnumAttrs = func(p Project, got Enum) {
		opened = true
		gotProj, gotEnum = p, got
	}
	p := Project{ID: 42, Name: "商城项目"}

	tt := ui.NewTester(func() { a.enumsView(p) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("订单状态") }) {
		t.Fatalf("枚举未加载: %v", tt.Texts())
	}
	tt.Frame()

	if err := tt.Click("订单状态"); err != nil {
		t.Fatal(err)
	}
	if !opened {
		t.Fatal("点击枚举卡片应调用 openEnumAttrs")
	}
	if gotProj != p || gotEnum.ID != e.ID || gotEnum.Name != e.Name {
		t.Errorf("openEnumAttrs 收到 %+v %+v, want %+v %+v", gotProj, gotEnum, p, e)
	}
}
