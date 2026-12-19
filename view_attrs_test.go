package main

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAttrWindowTitle(t *testing.T) {
	p := Project{Name: "商城项目"}
	if got, want := attrWindowTitle(p, Model{Name: "订单模型", Code: "Order"}), "商城项目_订单模型(Order)"; got != want {
		t.Errorf("attrWindowTitle = %q, want %q", got, want)
	}
	// 模型没有编码时不显示括号部分。
	if got, want := attrWindowTitle(p, Model{Name: "订单模型"}), "商城项目_订单模型"; got != want {
		t.Errorf("attrWindowTitle(无编码) = %q, want %q", got, want)
	}
}

func TestFilterAttrsAndInitials(t *testing.T) {
	attrs := []ModelAttr{
		{ID: 3, Name: "订单编号", Code: "orderNo"},
		{ID: 2, Name: "客户", Code: "customerId"},
		{ID: 1, Name: "状态", Code: "status"},
	}
	if got := filterAttrs(attrs, "order"); len(got) != 1 || got[0].ID != 3 {
		t.Errorf("filterAttrs(order) 应按代码忽略大小写命中: %+v", got)
	}
	if got := filterAttrs(attrs, "客户"); len(got) != 1 || got[0].ID != 2 {
		t.Errorf("filterAttrs(客户) = %+v", got)
	}
	if got := filterAttrs(attrs, ""); len(got) != 3 {
		t.Errorf("filterAttrs(空) = %+v", got)
	}
	if got := attrInitials(attrs); !slices.Equal(got, []string{"D", "K", "Z"}) {
		t.Errorf("attrInitials = %v, want [D K Z]", got)
	}
	if got := attrCodeInitials(attrs); !slices.Equal(got, []string{"C", "O", "S"}) {
		t.Errorf("attrCodeInitials = %v, want [C O S]", got)
	}
	// 空代码归入 "#"：与模型编码索引同一套规则。
	if got := attrCodeInitials([]ModelAttr{{Code: ""}}); !slices.Equal(got, []string{"#"}) {
		t.Errorf("空代码的索引 = %v, want [#]", got)
	}
}

func TestAttrLabels(t *testing.T) {
	for value, want := range map[string]string{
		"dwJavaString":        "字符串",
		"dwJavaInt":           "整型",
		"dwJavaDouble":        "浮点数",
		"dwJavaLong":          "长整型",
		"dwJavaManyToManyStr": "字符串风格中间表",
		"":                    "-",
	} {
		if got := javaTypeLabel(value); got != want {
			t.Errorf("javaTypeLabel(%q) = %q, want %q", value, got, want)
		}
	}
	cases := []struct {
		attr      ModelAttr
		enumName  string // 关联枚举解析出的名称
		modelName string // 关联模型解析出的名称
		want      string
	}{
		{attr: ModelAttr{JoinType: "joinNone"}, want: "不关联"},
		{attr: ModelAttr{JoinType: "joinEnum", DwEnum: "301"}, enumName: "订单状态枚举", want: "关联枚举 订单状态枚举"},
		// 枚举名称解析不到时回落到枚举 ID。
		{attr: ModelAttr{JoinType: "joinEnum", DwEnum: "301"}, want: "关联枚举 301"},
		{attr: ModelAttr{JoinType: "joinModel", DwModelJoin: "77"}, modelName: "客户模型", want: "关联模型 客户模型"},
		// 模型名称解析不到时回落到模型 ID。
		{attr: ModelAttr{JoinType: "joinModel", DwModelJoin: "77"}, want: "关联模型 77"},
		{attr: ModelAttr{JoinType: "joinModel"}, want: "关联模型 -"},
		{attr: ModelAttr{}, want: "-"},
	}
	for _, c := range cases {
		if got := attrJoinText(c.attr, c.enumName, c.modelName); got != c.want {
			t.Errorf("attrJoinText(%+v, %q, %q) = %q, want %q", c.attr, c.enumName, c.modelName, got, c.want)
		}
	}
}

// TestAttrEnumIDs 验证从属性数据收集关联枚举 ID：只取 joinEnum、去重、忽略非法值。
func TestAttrEnumIDs(t *testing.T) {
	attrs := []ModelAttr{
		{ID: 5, JoinType: "joinEnum", DwEnum: "301"},
		{ID: 4, JoinType: "joinEnum", DwEnum: "302 "},
		{ID: 3, JoinType: "joinEnum", DwEnum: "301"},  // 重复 ID 只保留一个
		{ID: 2, JoinType: "joinModel", DwEnum: "303"}, // 不是关联枚举，跳过
		{ID: 1, JoinType: "joinEnum", DwEnum: ""},     // 空 ID 跳过
	}
	if got, want := attrEnumIDs(attrs), []int64{301, 302}; !slices.Equal(got, want) {
		t.Errorf("attrEnumIDs = %v, want %v", got, want)
	}
	if got := attrEnumIDs(nil); len(got) != 0 {
		t.Errorf("空数据应得到空 ID 列表: %v", got)
	}
}

// TestAttrModelJoinIDs 验证从属性数据收集关联模型 ID：只取 joinModel、去重、忽略非法值。
func TestAttrModelJoinIDs(t *testing.T) {
	attrs := []ModelAttr{
		{ID: 5, JoinType: "joinModel", DwModelJoin: "77"},
		{ID: 4, JoinType: "joinModel", DwModelJoin: "78 "},
		{ID: 3, JoinType: "joinModel", DwModelJoin: "77"}, // 重复 ID 只保留一个
		{ID: 2, JoinType: "joinEnum", DwModelJoin: "79"},  // 不是关联模型，跳过
		{ID: 1, JoinType: "joinModel", DwModelJoin: ""},   // 空 ID 跳过
	}
	if got, want := attrModelJoinIDs(attrs), []int64{77, 78}; !slices.Equal(got, want) {
		t.Errorf("attrModelJoinIDs = %v, want %v", got, want)
	}
	if got := attrModelJoinIDs(nil); len(got) != 0 {
		t.Errorf("空数据应得到空 ID 列表: %v", got)
	}
}

// TestAttrJoinLinkColors 验证关联枚举与关联模型的链接使用不同颜色，便于区分两种关联目标。
func TestAttrJoinLinkColors(t *testing.T) {
	enumColor := s.Resolve(attrEnumJoinLink).TextColor()
	modelColor := s.Resolve(attrModelJoinLink).TextColor()
	if enumColor == modelColor {
		t.Errorf("关联枚举与关联模型的链接颜色相同: %v", enumColor)
	}
}

func TestJavaTypeTagColors(t *testing.T) {
	// 未知或空类型用次要文字色。
	if got := javaTypeTagColor(""); got != s.Palette.TextMuted {
		t.Errorf("空类型的标签颜色 = %v, want TextMuted", got)
	}
	// 每种已知类型颜色互不相同，便于区分。
	seen := map[s.Color]string{}
	for _, kind := range []string{
		"dwJavaString", "dwJavaInt", "dwJavaDouble", "dwJavaLong", "dwJavaManyToManyStr",
	} {
		c := javaTypeTagColor(kind)
		if prev, ok := seen[c]; ok {
			t.Errorf("%s 与 %s 的标签颜色相同: %v", kind, prev, c)
		}
		seen[c] = kind
	}
}

// TestAttrHeaderDoubleClickCopies 验证搜索框左侧的标题可双击复制，单击不复制。
func TestAttrHeaderDoubleClickCopies(t *testing.T) {
	a := newApp()
	a.setStore(&fakeStore{attrs: []ModelAttr{{ID: 1, Name: "订单编号", Code: "orderNo"}}})
	title := "商城项目_订单模型(Order)"

	tt := ui.NewTester(func() {
		a.attrsView(Project{ID: 9, Name: "商城项目"}, Model{ID: 5, Name: "订单模型", Code: "Order"})
	}, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("订单编号") }) {
		t.Fatalf("属性未加载: %v", tt.Texts())
	}
	rect, ok := tt.Find(title)
	if !ok {
		t.Fatalf("找不到标题 %q: %v", title, tt.Texts())
	}

	tt.SetClipboard("sentinel")
	tt.ClickAt(rect.Center())
	if got := tt.Clipboard(); got != "sentinel" {
		t.Fatalf("单击标题不应复制，剪贴板为 %q", got)
	}
	// 同一位置的第二次按下记为双击。
	tt.PressButton(rect.Center(), 0, 2)
	tt.ReleaseButton(rect.Center(), 0)
	tt.Frame()
	if got := tt.Clipboard(); got != title {
		t.Fatalf("双击标题应复制 %q，实际 %q", title, got)
	}
	if tip := "已复制：" + title; !tt.HasText(tip) {
		t.Fatalf("复制后应显示提示 %q: %v", tip, tt.Texts())
	}
}

// TestAttrCardDoubleClickCopies 验证属性卡片的名称与代码可双击复制，单击不复制，
// 占位文案“无编码”不是真实数据也不复制。
func TestAttrCardDoubleClickCopies(t *testing.T) {
	a := newApp()
	a.setStore(&fakeStore{attrs: []ModelAttr{
		{ID: 2, Name: "订单编号", Code: "orderNo", DwJavaType: "dwJavaString"},
		{ID: 1, Name: "状态", Code: ""},
	}})
	tt := ui.NewTester(func() {
		a.attrsView(Project{ID: 9, Name: "商城项目"}, Model{ID: 5, Name: "订单模型", Code: "Order"})
	}, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("orderNo") }) {
		t.Fatalf("属性未加载: %v", tt.Texts())
	}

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

	// 名称：宫格把整张卡片标注为属性名，Find 拿到的是卡片矩形，
	// 按卡片内边距（18）取名称行。
	card, ok := tt.Find("订单编号")
	if !ok || card.H < 100 {
		t.Fatalf("应找到属性卡片，实际 %+v", card)
	}
	doubleClick(ui.Point{X: card.X + 30, Y: card.Y + 30}, "订单编号")

	// 代码。
	code, ok := tt.Find("orderNo")
	if !ok {
		t.Fatal("找不到代码文本")
	}
	doubleClick(code.Center(), "orderNo")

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
		t.Errorf("空编码的占位文案不应被复制，剪贴板为 %q", got)
	}
}

func TestAttrJavaTypes(t *testing.T) {
	attrs := []ModelAttr{
		{ID: 5, DwJavaType: "dwJavaLong"},
		{ID: 4, DwJavaType: "dwJavaString"},
		{ID: 3, DwJavaType: "dwJavaLong"}, // 重复类型只保留一个
		{ID: 2, DwJavaType: "dwJavaInt"},
		{ID: 1, DwJavaType: ""}, // 空类型不参与筛选
	}
	if got, want := attrJavaTypes(attrs), []string{"dwJavaString", "dwJavaInt", "dwJavaLong"}; !slices.Equal(got, want) {
		t.Errorf("attrJavaTypes = %v, want %v", got, want)
	}
	if got := attrJavaTypes(nil); len(got) != 0 {
		t.Errorf("空数据应得到空类型列表: %v", got)
	}
}

func TestAttrTypeOptions(t *testing.T) {
	attrs := []ModelAttr{
		{ID: 4, DwJavaType: "dwJavaLong", JoinType: "joinModel"},
		{ID: 3, DwJavaType: "dwJavaString", JoinType: "joinEnum"},
		{ID: 2, DwJavaType: "dwJavaString", JoinType: "joinNone"},
		{ID: 1, DwJavaType: "", JoinType: "joinNone"},
	}
	want := []string{"dwJavaString", "dwJavaLong", "joinEnum", "joinModel"}
	if got := attrTypeOptions(attrs); !slices.Equal(got, want) {
		t.Errorf("attrTypeOptions = %v, want %v", got, want)
	}
	// 没有关联枚举/关联模型时只列出字段类型。
	if got := attrTypeOptions([]ModelAttr{{DwJavaType: "dwJavaInt", JoinType: "joinNone"}}); !slices.Equal(got, []string{"dwJavaInt"}) {
		t.Errorf("无关联选项时的类型列表 = %v", got)
	}
	if got := attrTypeOptionLabel("joinEnum"); got != "关联枚举" {
		t.Errorf("attrTypeOptionLabel(joinEnum) = %q", got)
	}
	if got := attrTypeOptionLabel("dwJavaDouble"); got != "浮点数" {
		t.Errorf("attrTypeOptionLabel(dwJavaDouble) = %q", got)
	}
	// 关联筛选项按 joinType 匹配，其余按 dwJavaType 匹配。
	a := ModelAttr{DwJavaType: "dwJavaString", JoinType: "joinModel"}
	if !attrMatchesType(a, "joinModel") || attrMatchesType(a, "joinEnum") {
		t.Errorf("joinModel 匹配异常")
	}
	if !attrMatchesType(a, "dwJavaString") || attrMatchesType(a, "dwJavaInt") {
		t.Errorf("dwJavaString 匹配异常")
	}
}

// TestAttrTypeFilter 验证字段类型筛选：单选、再次点击取消、“全部”恢复，
// 且与名称索引按 AND 叠加（索引仍生效）。
func TestAttrTypeFilter(t *testing.T) {
	fs := &fakeStore{attrs: []ModelAttr{
		{ID: 4, Name: "商城订单", Code: "ShopOrder", DwJavaType: "dwJavaString", JoinType: "joinModel", DwModelJoin: "77"},
		{ID: 3, Name: "运力公司", Code: "Carrier", DwJavaType: "dwJavaLong", JoinType: "joinNone"},
		{ID: 2, Name: "学校图书", Code: "SchoolBook", DwJavaType: "dwJavaString", JoinType: "joinEnum", DwEnum: "301"},
		{ID: 1, Name: "状态", Code: "status", DwJavaType: "dwJavaInt", JoinType: "joinNone"},
	}}
	a := newApp()
	a.setStore(fs)

	tt := ui.NewTester(func() {
		a.attrsView(Project{ID: 9, Name: "商城项目"}, Model{ID: 5, Name: "订单模型"})
	}, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("商城订单") }) {
		t.Fatalf("属性未加载: %v", tt.Texts())
	}
	tt.Frame()

	// 类型筛选行：标签、“全部”、各字段类型与追加的关联枚举/关联模型。
	for _, want := range []string{"类型 全部", "类型 字符串", "类型 整型", "类型 长整型", "类型 关联枚举", "类型 关联模型"} {
		if !slices.Contains(tt.Texts(), want) {
			t.Errorf("缺少类型筛选项 %q: %v", want, tt.Texts())
		}
	}

	all := []string{"商城订单", "运力公司", "学校图书", "状态"}
	visible := func(names ...string) func() bool {
		return func() bool {
			texts := tt.Texts()
			for _, n := range all {
				if got := slices.Contains(texts, n); got != slices.Contains(names, n) {
					return false
				}
			}
			return true
		}
	}

	// 选“字符串”：只剩两个字符串类型的属性。
	if err := tt.Click("类型 字符串"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("商城订单", "学校图书")) {
		t.Fatalf("类型筛选异常: %v", tt.Texts())
	}

	// 叠加名称索引 X：类型与索引按 AND 组合，只剩“学校图书”。
	if err := tt.Click("名称索引 X"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("学校图书")) {
		t.Fatalf("类型 + 索引组合异常: %v", tt.Texts())
	}

	// 点类型“全部”只清类型，名称索引仍生效。
	if err := tt.Click("类型 全部"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("学校图书") || tt.HasText("商城订单") || tt.HasText("运力公司") {
		t.Fatalf("清除类型后应保留名称索引 X: %v", tt.Texts())
	}

	// 类型与索引无交集时显示筛选空状态，索引行仍可操作。
	if err := tt.Click("类型 长整型"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return tt.HasText("没有符合当前筛选的属性") }) {
		t.Fatalf("无交集时应显示筛选空状态: %v", tt.Texts())
	}

	// 取消索引后，长整型筛选还剩“运力公司”。
	if err := tt.Click("名称索引 全部"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("运力公司")) {
		t.Fatalf("取消索引后应只剩运力公司: %v", tt.Texts())
	}
	// 再次点击已选类型可取消，恢复全部。
	if err := tt.Click("类型 长整型"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible(all...)) {
		t.Fatalf("再次点击类型应取消筛选: %v", tt.Texts())
	}

	// 追加的关联筛选项：关联枚举只剩学校图书，切到关联模型只剩商城订单（单选互斥）。
	if err := tt.Click("类型 关联枚举"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("学校图书")) {
		t.Fatalf("关联枚举筛选异常: %v", tt.Texts())
	}
	if err := tt.Click("类型 关联模型"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible("商城订单")) {
		t.Fatalf("关联模型筛选异常: %v", tt.Texts())
	}
	// 再次点击已选的关联模型可取消。
	if err := tt.Click("类型 关联模型"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, visible(all...)) {
		t.Fatalf("再次点击关联模型应取消筛选: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

// TestAttrsView 直接渲染属性窗口的内容视图：加载、字段、顺序、两排索引与搜索。
func TestAttrsView(t *testing.T) {
	fs := &fakeStore{
		attrs: []ModelAttr{
			{ID: 30, Name: "订单编号", Code: "orderNo", MaxLength: "32", CreateTime: 1700000000000, LastTime: 1700000002000, JoinType: "joinNone", DwJavaType: "dwJavaString"},
			{ID: 20, Name: "客户", Code: "customerId", MaxLength: "20", JoinType: "joinModel", DwModelJoin: "77", DwJavaType: "dwJavaLong"},
			{ID: 10, Name: "状态", Code: "status", JoinType: "joinEnum", DwEnum: "301", DwJavaType: "dwJavaInt"},
		},
		// 关联模型 ID 77 解析成“客户模型”，关联枚举 ID 301 解析成“订单状态枚举”。
		refs:     []ModelRef{{ID: 77, Name: "客户模型", Code: "Customer"}},
		enumRefs: []Enum{{ID: 301, Name: "订单状态枚举", Code: "OrderStatus"}},
	}
	a := newApp()
	a.setStore(fs)
	// 点击关联模型/枚举名称会打开对应窗口，这里换成记录回调，避免创建真实原生窗口。
	var (
		openedRef  bool
		refProj    Project
		refModel   Model
		openedEnum bool
		enumProj   Project
		enumRef    Enum
	)
	a.openAttrs = func(p Project, m Model) {
		openedRef = true
		refProj, refModel = p, m
	}
	a.openEnumAttrs = func(p Project, e Enum) {
		openedEnum = true
		enumProj, enumRef = p, e
	}
	p := Project{ID: 9, Name: "商城项目"}
	m := Model{ID: 5, Name: "订单模型", Code: "Order"}

	tt := ui.NewTester(func() { a.attrsView(p, m) }, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("订单编号") }) {
		t.Fatalf("属性未加载: %v", tt.Texts())
	}
	tt.Frame()

	// 查询必须带上当前模型 ID；关联模型、关联枚举的 ID 由属性数据去重后批量查询。
	if fs.attrsModelID != 5 {
		t.Errorf("ModelAttrs 查询 dwModel = %d, want 5", fs.attrsModelID)
	}
	if !slices.Equal(fs.refIDs, []int64{77}) {
		t.Errorf("ModelRefs 收到的模型 ID = %v, want [77]", fs.refIDs)
	}
	if !slices.Equal(fs.enumRefIDs, []int64{301}) {
		t.Errorf("EnumRefs 收到的枚举 ID = %v, want [301]", fs.enumRefIDs)
	}

	texts := tt.Texts()
	join := strings.Join(texts, "|")
	for _, want := range []string{
		"商城项目_订单模型(Order)", // 窗口内顶部标题（OS 窗口标题由 attrWindowTitle 单独保证）
		"订单编号", "客户", "状态",
		"orderNo", "customerId", "status",
		"类型", "字符串", "长整型", "整型",
		"长度 32", "长度 20", "长度 -",
		"默认值 -",
		"不关联", "客户模型", "关联枚举 订单状态枚举",
		"创建 " + formatTime(1700000000000),
		"修改 " + formatTime(1700000002000),
	} {
		if !strings.Contains(join, want) {
			t.Errorf("缺少 %q: %v", want, texts)
		}
	}
	// 关联枚举展示名称而不是数字 ID。
	if tt.HasText("关联枚举 301") {
		t.Errorf("关联枚举不应再显示数字 ID: %v", texts)
	}
	// 属性没有分组：不应出现分组筛选行。
	for _, text := range texts {
		if strings.HasPrefix(text, "分组") {
			t.Errorf("属性页不应有分组索引: %v", texts)
		}
	}

	// 顺序与 store 返回一致（SQL 已按 id desc 排序）。
	i, j, k := slices.Index(texts, "订单编号"), slices.Index(texts, "客户"), slices.Index(texts, "状态")
	if !(i >= 0 && i < j && j < k) {
		t.Errorf("属性卡片顺序异常: 订单=%d 客户=%d 状态=%d, texts=%v", i, j, k, texts)
	}
	// 两排索引的行标签与各自的无障碍名称都应存在。
	for _, want := range []string{"名称", "编码", "名称索引 全部", "编码索引 全部", "名称索引 D", "编码索引 O"} {
		if !slices.Contains(texts, want) {
			t.Errorf("缺少索引行元素 %q: %v", want, texts)
		}
	}
	// 卡片应有正常宽度（与模型卡片同一套宫格尺寸）。
	if rect, ok := tt.Find("订单编号"); !ok {
		t.Error("找不到属性卡片")
	} else if rect.W < 250 {
		t.Errorf("属性卡片宽度异常塌陷: %.0f DIP", rect.W)
	}

	// 关联模型名称可点击：用关联模型的信息打开其属性窗口（沿用当前项目上下文）。
	if err := tt.Click("打开模型 客户模型"); err != nil {
		t.Fatal(err)
	}
	if !openedRef {
		t.Fatal("点击关联模型名称应调用 openAttrs")
	}
	if refProj != p || refModel.ID != 77 || refModel.Name != "客户模型" || refModel.Code != "Customer" {
		t.Errorf("openAttrs 收到 %+v %+v, want %+v %+v", refProj, refModel, p,
			Model{ID: 77, Name: "客户模型", Code: "Customer"})
	}

	// 关联枚举名称可点击：进入该枚举对应的枚举属性窗口（沿用当前项目上下文）；
	// 同一枚举重复点击由 openEnumAttrs 的窗口去重逻辑聚焦已有窗口。
	if err := tt.Click("打开枚举 订单状态枚举"); err != nil {
		t.Fatal(err)
	}
	if !openedEnum {
		t.Fatal("点击关联枚举名称应调用 openEnumAttrs")
	}
	if enumProj != p || enumRef.ID != 301 || enumRef.Name != "订单状态枚举" || enumRef.Code != "OrderStatus" {
		t.Errorf("openEnumAttrs 收到 %+v %+v, want %+v %+v", enumProj, enumRef, p,
			Enum{ID: 301, Name: "订单状态枚举", Code: "OrderStatus"})
	}

	// 名称排首字母筛选：点“名称索引 K”只剩名称首字母为 K 的客户。
	if err := tt.Click("名称索引 K"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("客户") && !tt.HasText("订单编号") && !tt.HasText("状态")
	}) {
		t.Fatalf("点名称 K 后应只剩客户: %v", tt.Texts())
	}
	// 两排互斥：再点编码 O，应替换名称条件，只剩 orderNo。
	if err := tt.Click("编码索引 O"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("订单编号") && !tt.HasText("客户") && !tt.HasText("状态")
	}) {
		t.Fatalf("切到编码 O 后应只剩订单编号: %v", tt.Texts())
	}
	// 点任意一排的“全部”清除索引选择。
	if err := tt.Click("编码索引 全部"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool {
		return tt.HasText("订单编号") && tt.HasText("客户") && tt.HasText("状态")
	}) {
		t.Fatalf("点编码“全部”后应恢复全部属性: %v", tt.Texts())
	}

	// 搜索：按名称或代码过滤。
	if err := tt.Click("搜索属性"); err != nil {
		t.Fatal(err)
	}
	tt.Type("order")
	if !runFrames(t, tt, func() bool { return !tt.HasText("客户") }) {
		t.Fatalf("搜索“order”后应过滤掉客户: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("订单编号") || tt.HasText("状态") {
		t.Errorf("搜索“order”后应只保留订单编号: %v", tt.Texts())
	}
	// 搜索无结果时的空状态文案。
	tt.Type("zzz")
	if !runFrames(t, tt, func() bool { return tt.HasText("没有匹配的属性") }) {
		t.Fatalf("搜索无结果时应显示提示: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}
