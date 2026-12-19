package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestModelWindowTitle(t *testing.T) {
	if got, want := modelWindowTitle(Project{Name: "北京项目"}), "北京项目_模型"; got != want {
		t.Errorf("modelWindowTitle = %q, want %q", got, want)
	}
}

func TestFilterModelsAndInitials(t *testing.T) {
	models := []Model{
		{ID: 3, Name: "北京模型", Code: "BJ-M1"},
		{ID: 2, Name: "上海模型", Code: "SH-M2"},
		{ID: 1, Name: "Alpha模型", Code: "AL-M3"},
	}
	if got := filterModels(models, "bj"); len(got) != 1 || got[0].ID != 3 {
		t.Errorf("filterModels(bj) = %+v", got)
	}
	if got := filterModels(models, "m2"); len(got) != 1 || got[0].ID != 2 {
		t.Errorf("filterModels(m2) 应按编码忽略大小写命中: %+v", got)
	}
	if got := filterModels(models, "模型"); len(got) != 3 {
		t.Errorf("filterModels(模型) = %+v", got)
	}
	if got := modelInitials(models); !slices.Equal(got, []string{"A", "B", "S"}) {
		t.Errorf("modelInitials = %v, want [A B S]", got)
	}
	// 编码首字母与名称首字母恰好同序：AL-M3→A、BJ-M1→B、SH-M2→S。
	if got := modelCodeInitials(models); !slices.Equal(got, []string{"A", "B", "S"}) {
		t.Errorf("modelCodeInitials = %v, want [A B S]", got)
	}
}

func TestModelCodeInitialsEdges(t *testing.T) {
	models := []Model{
		{ID: 1, Code: "bj-order"}, // 小写首字母同样归一为 B
		{ID: 2, Code: "BJ-CUST"},  // 与上一个重复，只保留一个 B
		{ID: 3, Code: "al-prod"},  // A
		{ID: 4, Code: "9X"},       // 数字排在 A-Z 之后
		{ID: 5, Code: ""},         // 无编码归入 "#"
		{ID: 6, Code: "-DASH"},    // 首字符是标点，跳过标点取 D
	}
	if got := modelCodeInitials(models); !slices.Equal(got, []string{"A", "B", "D", "9", "#"}) {
		t.Errorf("modelCodeInitials = %v, want [A B D 9 #]", got)
	}
}

// TestModelsView 直接渲染模型窗口的内容视图：加载、字段、顺序、索引与搜索。
func TestModelsView(t *testing.T) {
	fs := &fakeStore{models: []Model{
		{ID: 30, Name: "北京客户模型", Code: "BJ-CUST", DwModelGroup: "2001", CreateTime: 1700000000000, LastTime: 1700000002000},
		{ID: 20, Name: "上海订单模型", Code: "SH-ORDER", DwModelGroup: "2002", CreateTime: 1700000001000, LastTime: 1700000003000},
		{ID: 10, Name: "Alpha商品模型", Code: "AL-PROD"},
	}}
	fs.groups = []ModelGroup{{ID: 2002, Name: "图书"}, {ID: 2001, Name: "跑腿"}}
	a := newApp()
	p := Project{ID: 77, Name: "数据中台", Code: "DW-77"}
	a.setStore(fs)

	tt := ui.NewTester(func() { a.modelsView(p) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("北京客户模型") }) {
		t.Fatalf("模型未加载: %v", tt.Texts())
	}
	tt.Frame()

	// 查询必须带上当前项目 ID。
	if fs.modelsProjectID != 77 {
		t.Errorf("Models 查询 projectId = %d, want 77", fs.modelsProjectID)
	}

	texts := tt.Texts()
	join := strings.Join(texts, "|")
	for _, want := range []string{
		"数据中台_模型", // 窗口内顶部标题（OS 窗口标题由 modelWindowTitle 单独保证）
		"北京客户模型", "上海订单模型", "Alpha商品模型",
		"BJ-CUST", "SH-ORDER",
		"创建 " + formatTime(1700000000000),
		"修改 " + formatTime(1700000002000),
	} {
		if !strings.Contains(join, want) {
			t.Errorf("缺少 %q: %v", want, texts)
		}
	}
	// 卡片上不展示分组：分组 ID 只用于筛选，界面显示的是分组名称。
	if tt.HasText("2001") || tt.HasText("2002") {
		t.Errorf("卡片不应展示分组 ID: %v", texts)
	}
	// 分组筛选行：标签 + “全部” + 各分组名；分组 ID 由模型数据去重得到。
	if !slices.Equal(fs.groupIDs, []int64{2001, 2002}) {
		t.Errorf("ModelGroups 收到的分组 ID = %v, want [2001 2002]", fs.groupIDs)
	}
	for _, want := range []string{"分组", "分组 全部", "分组 图书", "分组 跑腿"} {
		if !slices.Contains(texts, want) {
			t.Errorf("缺少分组筛选项 %q: %v", want, texts)
		}
	}

	// 顺序与 store 返回一致（SQL 已按 id desc 排序）。
	i, j, k := slices.Index(texts, "北京客户模型"), slices.Index(texts, "上海订单模型"), slices.Index(texts, "Alpha商品模型")
	if !(i >= 0 && i < j && j < k) {
		t.Errorf("模型卡片顺序异常: 北京=%d 上海=%d Alpha=%d, texts=%v", i, j, k, texts)
	}
	// 索引条包含各首字母（名称排与编码排字母集合相同，子文本仍为单字母）。
	for _, letter := range []string{"A", "B", "S"} {
		if !slices.Contains(texts, letter) {
			t.Errorf("索引条缺少 %q: %v", letter, texts)
		}
	}
	// 两排索引的行标签与各自的无障碍名称都应存在。
	for _, want := range []string{"名称", "编码", "名称索引 B", "编码索引 B", "名称索引 全部", "编码索引 全部"} {
		if !slices.Contains(texts, want) {
			t.Errorf("缺少索引行元素 %q: %v", want, texts)
		}
	}
	// 卡片应有正常宽度（与项目卡片同一套宫格尺寸）。
	if rect, ok := tt.Find("北京客户模型"); !ok {
		t.Error("找不到模型卡片")
	} else if rect.W < 250 {
		t.Errorf("模型卡片宽度异常塌陷: %.0f DIP", rect.W)
	}

	// 名称排首字母筛选：点“名称索引 B”只剩名称首字母为 B 的北京模型。
	if err := tt.Click("名称索引 B"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return !tt.HasText("上海订单模型") }) {
		t.Fatalf("点名称 B 后应过滤掉上海: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("北京客户模型") || tt.HasText("Alpha商品模型") {
		t.Errorf("点名称 B 后应只保留北京: %v", tt.Texts())
	}
	// 再次点击同一个字母可取消，恢复全部。
	if err := tt.Click("名称索引 B"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return tt.HasText("Alpha商品模型") && tt.HasText("上海订单模型") }) {
		t.Fatalf("再次点击名称 B 应取消筛选: %v", tt.Texts())
	}

	// 编码排首字母筛选：点“编码索引 B”只剩编码 BJ-CUST（首字母 B）的北京模型。
	if err := tt.Click("编码索引 B"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("北京客户模型") && !tt.HasText("上海订单模型") && !tt.HasText("Alpha商品模型")
	}) {
		t.Fatalf("点编码 B 后应只保留 BJ-CUST: %v", tt.Texts())
	}

	// 两排互斥：编码 B 生效时再点名称 A，应整体替换为名称 A（编码条件被清除），只保留 Alpha。
	// 若错误地按 AND 组合，名称 A 与编码 B 无交集会得到空列表。
	if err := tt.Click("名称索引 A"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("Alpha商品模型") && !tt.HasText("北京客户模型") && !tt.HasText("上海订单模型")
	}) {
		t.Fatalf("互斥切换到名称 A 后应只保留 Alpha: %v", tt.Texts())
	}
	// 点当前排（名称）的“全部”恢复所有模型。
	if err := tt.Click("名称索引 全部"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("北京客户模型") && tt.HasText("上海订单模型") && tt.HasText("Alpha商品模型")
	}) {
		t.Fatalf("点名称“全部”后应恢复所有模型: %v", tt.Texts())
	}

	// 任意一排的“全部”都是清除整个索引选择：编码 B 生效时，点名称排的“全部”也应恢复。
	if err := tt.Click("编码索引 B"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return !tt.HasText("Alpha商品模型") }) {
		t.Fatalf("重新点编码 B 后应再次过滤: %v", tt.Texts())
	}
	if err := tt.Click("名称索引 全部"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("北京客户模型") && tt.HasText("上海订单模型") && tt.HasText("Alpha商品模型")
	}) {
		t.Fatalf("点另一排的“全部”也应清除索引筛选: %v", tt.Texts())
	}

	// 搜索：按名称过滤。
	if err := tt.Click("搜索模型"); err != nil {
		t.Fatal(err)
	}
	tt.Type("订单")
	if !runFrames(t, tt, func() bool { return !tt.HasText("北京客户模型") }) {
		t.Fatalf("搜索“订单”后应过滤掉北京: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("上海订单模型") {
		t.Errorf("搜索“订单”后应保留上海订单模型: %v", tt.Texts())
	}
	if tt.HasText("Alpha商品模型") {
		t.Errorf("搜索“订单”后不应出现 Alpha: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

// TestModelIndexRowsMutuallyExclusive 用名称/编码首字母集合不同的数据，
// 显式验证在两排之间来回切换时，新选择会替换掉另一排的旧选择（而非叠加）。
func TestModelIndexRowsMutuallyExclusive(t *testing.T) {
	fs := &fakeStore{models: []Model{
		{ID: 3, Name: "逝者", Code: "DeceasedPerson"}, // 名称 S，编码 D
		{ID: 2, Name: "版本", Code: "Version"},        // 名称 B，编码 V
		{ID: 1, Name: "日志", Code: "Log"},            // 名称 R，编码 L
	}}
	a := newApp()
	a.setStore(fs)
	p := Project{ID: 9, Name: "互斥索引项目"}

	tt := ui.NewTester(func() { a.modelsView(p) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("DeceasedPerson") }) {
		t.Fatalf("模型未加载: %v", tt.Texts())
	}

	// 名称 S：只剩“逝者”。
	if err := tt.Click("名称索引 S"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("逝者") && !tt.HasText("版本") && !tt.HasText("日志")
	}) {
		t.Fatalf("名称 S 应只剩逝者: %v", tt.Texts())
	}

	// 切到编码 V：旧的名称 S 必须被清除，只剩“版本”。
	// 若名称条件残留并与编码按 AND 组合，S∩V 为空，会错误地得到空列表。
	if err := tt.Click("编码索引 V"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("版本") && !tt.HasText("逝者") && !tt.HasText("日志")
	}) {
		t.Fatalf("切换到编码 V 后应只剩版本: %v", tt.Texts())
	}

	// 再切回名称 R：编码 V 被清除，只剩“日志”。
	if err := tt.Click("名称索引 R"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("日志") && !tt.HasText("版本") && !tt.HasText("逝者")
	}) {
		t.Fatalf("切换到名称 R 后应只剩日志: %v", tt.Texts())
	}

	// 编码排的“全部”同样清空当前（名称排）选择。
	if err := tt.Click("编码索引 全部"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("逝者") && tt.HasText("版本") && tt.HasText("日志")
	}) {
		t.Fatalf("编码“全部”应恢复全部模型: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

// TestModelGroupIDs 验证从模型数据收集分组 ID：去重、忽略空值与非法值。
func TestModelGroupIDs(t *testing.T) {
	models := []Model{
		{ID: 4, DwModelGroup: "2002"},
		{ID: 3, DwModelGroup: "2001 "},
		{ID: 2, DwModelGroup: "2002"},
		{ID: 1, DwModelGroup: ""},
		{ID: 5, DwModelGroup: "abc"},
	}
	if got := modelGroupIDs(models); !slices.Equal(got, []int64{2002, 2001}) {
		t.Errorf("modelGroupIDs = %v, want [2002 2001]", got)
	}
	if got := modelGroupIDs(nil); len(got) != 0 {
		t.Errorf("空模型应得到空分组 ID: %v", got)
	}
}

// TestModelGroupFilter 验证分组筛选：单选、再次点击取消、“全部”恢复，
// 且与名称索引按 AND 叠加（索引仍生效）。
func TestModelGroupFilter(t *testing.T) {
	fs := &fakeStore{
		models: []Model{
			{ID: 4, Name: "商城订单", Code: "ShopOrder", DwModelGroup: "2001"},
			{ID: 3, Name: "运力公司", Code: "Carrier", DwModelGroup: "2002"},
			{ID: 2, Name: "学校图书", Code: "SchoolBook", DwModelGroup: "2002"},
			{ID: 1, Name: "无分组模型", Code: "NoGroup"},
		},
		groups: []ModelGroup{{ID: 2002, Name: "图书"}, {ID: 2001, Name: "跑腿"}},
	}
	a := newApp()
	a.setStore(fs)

	tt := ui.NewTester(func() { a.modelsView(Project{ID: 9, Name: "分组项目"}) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("商城订单") }) {
		t.Fatalf("模型未加载: %v", tt.Texts())
	}
	tt.Frame()

	visible := func(names ...string) func() bool {
		return func() bool {
			texts := tt.Texts()
			for _, n := range append([]string{"商城订单", "运力公司", "学校图书", "无分组模型"}, names...) {
				want := slices.Contains(names, n)
				if got := slices.Contains(texts, n); got != want {
					return false
				}
			}
			return true
		}
	}

	// 选“图书”：只剩该分组的两个模型。
	if err := tt.Click("分组 图书"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("运力公司", "学校图书")) {
		t.Fatalf("分组筛选异常: %v", tt.Texts())
	}

	// 叠加名称索引 X：分组与索引按 AND 组合，只剩“学校图书”。
	if err := tt.Click("名称索引 X"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("学校图书")) {
		t.Fatalf("分组 + 索引组合异常: %v", tt.Texts())
	}

	// 点分组“全部”只清分组，名称索引仍生效。
	if err := tt.Click("分组 全部"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("学校图书") || tt.HasText("运力公司") || tt.HasText("商城订单") {
		t.Fatalf("清除分组后应保留名称索引 X: %v", tt.Texts())
	}

	// 取消名称索引，恢复全部；再验证再次点击已选分组可取消。
	all := []string{"商城订单", "运力公司", "学校图书", "无分组模型"}
	if err := tt.Click("名称索引 X"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible(all...)) {
		t.Fatalf("取消索引后应恢复全部: %v", tt.Texts())
	}
	if err := tt.Click("分组 跑腿"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("商城订单")) {
		t.Fatalf("分组“跑腿”应只剩商城订单: %v", tt.Texts())
	}
	if err := tt.Click("分组 跑腿"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible(all...)) {
		t.Fatalf("再次点击分组应取消筛选: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

// TestModelCardDoubleClickCopies 验证模型卡片的名称与编码可双击复制，
// 单击不复制，占位文案“无编码”不是真实数据也不复制。
func TestModelCardDoubleClickCopies(t *testing.T) {
	fs := &fakeStore{models: []Model{
		{ID: 3, Name: "逝者", Code: "DeceasedPerson"},
		{ID: 2, Name: "空编码模型", Code: ""},
	}}
	a := newApp()
	a.setStore(fs)
	// 单击卡片会打开属性窗口，这里换成空回调，避免在测试里创建真实原生窗口。
	a.openAttrs = func(Project, Model) {}
	tt := ui.NewTester(func() { a.modelsView(Project{ID: 9, Name: "测试项目"}) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("DeceasedPerson") }) {
		t.Fatalf("模型未加载: %v", tt.Texts())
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
		// 复制成功后窗口内应出现小提示。
		if tip := "已复制：" + want; !tt.HasText(tip) {
			t.Fatalf("双击 %v 后应显示提示 %q: %v", p, tip, tt.Texts())
		}
	}

	tt.SetClipboard("sentinel")

	// 名称：宫格把整张卡片标注为模型名，Find 拿到的是卡片矩形，
	// 按卡片内边距（18）加名称行高的一半取名称文本。
	card, ok := tt.Find("逝者")
	if !ok || card.H < 100 {
		t.Fatalf("应找到模型卡片，实际 %+v", card)
	}
	doubleClick(ui.Point{X: card.X + 30, Y: card.Y + 30}, "逝者")

	// 编码：卡片标签是模型名，Find 能直接定位到编码文本。
	code, ok := tt.Find("DeceasedPerson")
	if !ok {
		t.Fatal("找不到编码文本")
	}
	doubleClick(code.Center(), "DeceasedPerson")

	// 空编码显示为占位文案，不是真实数据，双击不复制。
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
		t.Errorf("空编码的占位文案不应被复制，剪贴板为 %q", got)
	}
}

// TestProjectCardModelButtonOpensWindow 验证项目卡片上的“模型”按钮
// 用所属项目触发 openModels（测试中替换为记录回调，避免创建真实原生窗口）。
func TestProjectCardModelButtonOpensWindow(t *testing.T) {
	a := newApp()
	a.page.Set(pageProjects)
	a.user.Set(&User{ID: 1, Name: "张三", UserName: "zhangsan"})
	p := Project{ID: 42, Name: "数据仓库项目", Code: "DW-42"}
	a.setStore(&fakeStore{projects: []Project{p}})

	var (
		opened  bool
		gotProj Project
	)
	a.openModels = func(q Project) {
		opened = true
		gotProj = q
	}

	tt := ui.NewTester(a.view, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("数据仓库项目") }) {
		t.Fatalf("项目未加载: %v", tt.Texts())
	}
	tt.Frame()

	if err := tt.Click("模型"); err != nil {
		t.Fatal(err)
	}
	if !opened {
		t.Fatal("点击“模型”应调用 openModels")
	}
	if gotProj.ID != p.ID || gotProj.Name != p.Name {
		t.Errorf("openModels 收到 %+v, want %+v", gotProj, p)
	}
}

// TestModelCardClickOpensAttrsWindow 验证点击模型卡片用所属项目与模型触发 openAttrs
// （测试中替换为记录回调，避免创建真实原生窗口）。
func TestModelCardClickOpensAttrsWindow(t *testing.T) {
	m := Model{ID: 5, Name: "订单模型", Code: "Order"}
	a := newApp()
	a.setStore(&fakeStore{models: []Model{m}})

	var (
		opened   bool
		gotProj  Project
		gotModel Model
	)
	a.openAttrs = func(p Project, got Model) {
		opened = true
		gotProj, gotModel = p, got
	}
	p := Project{ID: 42, Name: "商城项目"}

	tt := ui.NewTester(func() { a.modelsView(p) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("订单模型") }) {
		t.Fatalf("模型未加载: %v", tt.Texts())
	}
	tt.Frame()

	if err := tt.Click("订单模型"); err != nil {
		t.Fatal(err)
	}
	if !opened {
		t.Fatal("点击模型卡片应调用 openAttrs")
	}
	if gotProj != p || gotModel.ID != m.ID || gotModel.Name != m.Name {
		t.Errorf("openAttrs 收到 %+v %+v, want %+v %+v", gotProj, gotModel, p, m)
	}
}
