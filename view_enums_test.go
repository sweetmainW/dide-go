package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEnumWindowTitle(t *testing.T) {
	if got, want := enumWindowTitle(Project{Name: "北京项目"}), "北京项目_枚举"; got != want {
		t.Errorf("enumWindowTitle = %q, want %q", got, want)
	}
}

func TestFilterEnumsAndInitials(t *testing.T) {
	enums := []Enum{
		{ID: 3, Name: "订单状态", Code: "OrderStatus"},
		{ID: 2, Name: "客户等级", Code: "customerLevel"},
		{ID: 1, Name: "Alpha枚举", Code: "AL-ENUM"},
	}
	if got := filterEnums(enums, "order"); len(got) != 1 || got[0].ID != 3 {
		t.Errorf("filterEnums(order) 应按代码忽略大小写命中: %+v", got)
	}
	if got := filterEnums(enums, "客户"); len(got) != 1 || got[0].ID != 2 {
		t.Errorf("filterEnums(客户) = %+v", got)
	}
	if got := filterEnums(enums, ""); len(got) != 3 {
		t.Errorf("filterEnums(空) = %+v", got)
	}
	if got := enumInitials(enums); !slices.Equal(got, []string{"A", "D", "K"}) {
		t.Errorf("enumInitials = %v, want [A D K]", got)
	}
	if got := enumCodeInitials(enums); !slices.Equal(got, []string{"A", "C", "O"}) {
		t.Errorf("enumCodeInitials = %v, want [A C O]", got)
	}
	// 空代码归入 "#"：与模型编码索引同一套规则。
	if got := enumCodeInitials([]Enum{{Code: ""}}); !slices.Equal(got, []string{"#"}) {
		t.Errorf("空代码的索引 = %v, want [#]", got)
	}
}

// TestEnumsView 直接渲染枚举窗口的内容视图：加载、字段、顺序、两排索引与搜索。
func TestEnumsView(t *testing.T) {
	fs := &fakeStore{enums: []Enum{
		{ID: 30, Name: "订单状态", Code: "OrderStatus", CreateTime: 1700000000000, LastTime: 1700000002000},
		{ID: 20, Name: "客户等级", Code: "CustomerLevel", CreateTime: 1700000001000, LastTime: 1700000003000},
		{ID: 10, Name: "Alpha枚举", Code: "AL-ENUM"},
	}}
	a := newApp()
	p := Project{ID: 77, Name: "数据中台", Code: "DW-77"}
	a.setStore(fs)

	tt := ui.NewTester(func() { a.enumsView(p) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("订单状态") }) {
		t.Fatalf("枚举未加载: %v", tt.Texts())
	}
	tt.Frame()

	// 查询必须带上当前项目 ID。
	if fs.enumsProjectID != 77 {
		t.Errorf("Enums 查询 projectId = %d, want 77", fs.enumsProjectID)
	}

	texts := tt.Texts()
	join := strings.Join(texts, "|")
	for _, want := range []string{
		"数据中台_枚举", // 窗口内顶部标题（OS 窗口标题由 enumWindowTitle 单独保证）
		"订单状态", "客户等级", "Alpha枚举",
		"OrderStatus", "CustomerLevel",
		"创建 " + formatTime(1700000000000),
		"修改 " + formatTime(1700000002000),
	} {
		if !strings.Contains(join, want) {
			t.Errorf("缺少 %q: %v", want, texts)
		}
	}

	// 顺序与 store 返回一致（SQL 已按 id desc 排序）。
	i, j, k := slices.Index(texts, "订单状态"), slices.Index(texts, "客户等级"), slices.Index(texts, "Alpha枚举")
	if !(i >= 0 && i < j && j < k) {
		t.Errorf("枚举卡片顺序异常: 订单=%d 客户=%d Alpha=%d, texts=%v", i, j, k, texts)
	}
	// 两排索引的行标签与各自的无障碍名称都应存在。
	for _, want := range []string{"名称", "编码", "名称索引 D", "编码索引 C", "名称索引 全部", "编码索引 全部"} {
		if !slices.Contains(texts, want) {
			t.Errorf("缺少索引行元素 %q: %v", want, texts)
		}
	}
	// 卡片应有正常宽度（与模型卡片同一套宫格尺寸）。
	if rect, ok := tt.Find("订单状态"); !ok {
		t.Error("找不到枚举卡片")
	} else if rect.W < 250 {
		t.Errorf("枚举卡片宽度异常塌陷: %.0f DIP", rect.W)
	}

	// 名称排首字母筛选：点“名称索引 D”只剩名称首字母为 D 的订单状态。
	if err := tt.Click("名称索引 D"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return !tt.HasText("客户等级") && !tt.HasText("Alpha枚举") }) {
		t.Fatalf("点名称 D 后应只保留订单状态: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("订单状态") {
		t.Errorf("点名称 D 后应保留订单状态: %v", tt.Texts())
	}

	// 两排互斥：点“编码索引 C”应替换掉名称 D 的选择，只剩客户等级。
	if err := tt.Click("编码索引 C"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("客户等级") && !tt.HasText("订单状态") && !tt.HasText("Alpha枚举")
	}) {
		t.Fatalf("点编码 C 后应只保留客户等级: %v", tt.Texts())
	}

	// 任意一排的“全部”清空整个索引选择，恢复全部枚举。
	if err := tt.Click("名称索引 全部"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("订单状态") && tt.HasText("客户等级") && tt.HasText("Alpha枚举")
	}) {
		t.Fatalf("点“全部”后应恢复所有枚举: %v", tt.Texts())
	}

	// 搜索：按名称过滤。
	if err := tt.Click("搜索枚举"); err != nil {
		t.Fatal(err)
	}
	tt.Type("客户")
	if !runFrames(t, tt, func() bool { return !tt.HasText("订单状态") }) {
		t.Fatalf("搜索“客户”后应过滤掉订单状态: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("客户等级") {
		t.Errorf("搜索“客户”后应保留客户等级: %v", tt.Texts())
	}
	if tt.HasText("Alpha枚举") {
		t.Errorf("搜索“客户”后不应出现 Alpha枚举: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

// TestEnumsViewEmpty 验证空数据显示“暂无枚举”、空编码显示占位文案。
func TestEnumsViewEmpty(t *testing.T) {
	a := newApp()
	a.setStore(&fakeStore{})

	tt := ui.NewTester(func() { a.enumsView(Project{ID: 1, Name: "空项目"}) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("暂无枚举") }) {
		t.Fatalf("空数据应显示暂无枚举: %v", tt.Texts())
	}

	b := newApp()
	b.setStore(&fakeStore{enums: []Enum{{ID: 1, Name: "空编码枚举"}}})
	tt2 := ui.NewTester(func() { b.enumsView(Project{ID: 1, Name: "空项目"}) }, 1000, 720)
	if !runFrames(t, tt2, func() bool { return tt2.HasText("空编码枚举") }) {
		t.Fatalf("枚举未加载: %v", tt2.Texts())
	}
	if !tt2.HasText("无编码") {
		t.Errorf("空编码应显示占位文案“无编码”: %v", tt2.Texts())
	}
}

// TestProjectCardEnumButtonOpensWindow 验证项目卡片上的“枚举”按钮
// 用所属项目触发 openEnums（测试中替换为记录回调，避免创建真实原生窗口）。
func TestProjectCardEnumButtonOpensWindow(t *testing.T) {
	a := newApp()
	a.page.Set(pageProjects)
	a.user.Set(&User{ID: 1, Name: "张三", UserName: "zhangsan"})
	p := Project{ID: 42, Name: "数据仓库项目", Code: "DW-42"}
	a.setStore(&fakeStore{projects: []Project{p}})

	var (
		opened  bool
		gotProj Project
	)
	a.openEnums = func(q Project) {
		opened = true
		gotProj = q
	}

	tt := ui.NewTester(a.view, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("数据仓库项目") }) {
		t.Fatalf("项目未加载: %v", tt.Texts())
	}
	tt.Frame()

	if err := tt.Click("枚举"); err != nil {
		t.Fatal(err)
	}
	if !opened {
		t.Fatal("点击“枚举”应调用 openEnums")
	}
	if gotProj.ID != p.ID || gotProj.Name != p.Name {
		t.Errorf("openEnums 收到 %+v, want %+v", gotProj, p)
	}
}
