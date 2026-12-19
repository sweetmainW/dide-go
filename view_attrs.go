package main

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"dide-go/internal/logo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 属性卡片比模型卡片高：除名称、编码与两行时间外，还要展示类型、长度、默认值与关联。
const attrCardHeight = 264

// attrPageData 是属性页一次加载的数据：属性列表与其关联模型解析出的信息。
type attrPageData struct {
	Attrs     []ModelAttr
	ModelRefs map[int64]ModelRef
}

// attrRow 是属性卡片展示用的一行：属性本身加上关联模型解析出的 ID、名称与编码。
type attrRow struct {
	ModelAttr
	JoinID   int64
	JoinName string
	JoinCode string
}

// attrRows 把属性转换成卡片行，按关联模型 ID 补上模型信息（查不到时名称留空，卡片回落到 ID）。
func attrRows(attrs []ModelAttr, refs map[int64]ModelRef) []attrRow {
	out := make([]attrRow, len(attrs))
	for i, a := range attrs {
		row := attrRow{ModelAttr: a}
		if a.JoinType == "joinModel" {
			if id, err := strconv.ParseInt(strings.TrimSpace(a.DwModelJoin), 10, 64); err == nil {
				row.JoinID = id
				if ref, ok := refs[id]; ok {
					row.JoinName = ref.Name
					row.JoinCode = ref.Code
				}
			}
		}
		out[i] = row
	}
	return out
}

// 字段类型标签的颜色：每种 dwJavaType 一种颜色，浅色/深色外观各一套，
// 与页面主题一起切换。未知或空类型使用次要文字色。
var (
	javaTypeStringColor = s.LightDark(s.Hex("#007aff"), s.Hex("#0a84ff"))
	javaTypeIntColor    = s.LightDark(s.Hex("#248a3d"), s.Hex("#30d158"))
	javaTypeDoubleColor = s.LightDark(s.Hex("#b45309"), s.Hex("#ff9f0a"))
	javaTypeLongColor   = s.LightDark(s.Hex("#8f3ec2"), s.Hex("#bf5af2"))
	javaTypeManyColor   = s.LightDark(s.Hex("#0e7490"), s.Hex("#64d2ff"))
)

// javaTypeTagColor 返回字段类型标签的主题色。
func javaTypeTagColor(v string) s.Color {
	switch v {
	case "dwJavaString":
		return javaTypeStringColor
	case "dwJavaInt":
		return javaTypeIntColor
	case "dwJavaDouble":
		return javaTypeDoubleColor
	case "dwJavaLong":
		return javaTypeLongColor
	case "dwJavaManyToManyStr":
		return javaTypeManyColor
	}
	return s.Palette.TextMuted
}

// javaTypeTag 用当前类型对应的颜色画一个标签：淡色底、同色文字。
func javaTypeTag(v string) {
	color := javaTypeTagColor(v)
	ui.Badge(javaTypeLabel(v)).Style(
		s.Radius(4),
		s.Padding(2, 7),
		s.Background(color.Alpha(0.14)),
		s.TextColor(color),
	)
}

// attrsView 是“项目名_模型名”新窗口的内容：布局对齐模型列表页——
// 顶部为窗口标题与搜索框，其下是名称（拼音）、代码两排互斥的首字母索引条、
// 字段类型筛选行和属性卡片宫格。属性没有分组，因此没有分组筛选行；
// 每个窗口的搜索词、选中字母与选中类型都是本视图内的局部状态。
func (a *app) attrsView(p Project, m Model) {
	query := ui.NewSignal("")
	indexSel := ui.NewSignal(indexSelection{})
	// typeSel 是类型筛选选中的 dwJavaType 原始值，"" 表示全部。
	typeSel := ui.NewSignal("")

	applyTheme()
	ui.Column().Style(projectsPage).Draw(drawBackground).Children(func() {
		// 顶部：标志、“项目名_模型名(编码)”标题、搜索框。
		ui.Row().Style(headerRow).Children(func() {
			ui.Box().Style(s.Width(30), s.Height(30), s.Radius(7)).
				Draw(func(painter *ui.Painter, r ui.Rect) { logo.Draw(painter, r, 7) })
			title := attrWindowTitle(p, m)
			ui.Text(title).Style(appTitle, modelHeaderTitle).
				OnPointer(copyTextOnDoubleClick(title))
			ui.SearchField(query).
				Placeholder("搜索属性名称或代码").
				Label("搜索属性").
				Style(s.Grow(1), s.MinWidth(0))
		})

		ui.Loading(func() {
			busyRow("正在加载模型属性…")
		}, func() {
			ui.Errored(func(err error, reset func()) {
				ui.Column().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text(err.Error()).Style(errText)
					ui.Button("重试").OnClick(reset)
				})
			}, func() {
				st := a.getStore()
				data := ui.NewAsync[struct{}, attrPageData](nil,
					func(ctx context.Context, _ struct{}) (attrPageData, error) {
						if st == nil {
							return attrPageData{}, errors.New("数据库未连接，请重新登录")
						}
						attrs, err := st.ModelAttrs(ctx, m.ID)
						if err != nil {
							return attrPageData{}, err
						}
						// 关联模型 ID 一次性批量解析成名称，避免逐条查询。
						refs, err := st.ModelRefs(ctx, attrModelJoinIDs(attrs))
						if err != nil {
							return attrPageData{}, err
						}
						names := make(map[int64]ModelRef, len(refs))
						for _, r := range refs {
							names[r.ID] = r
						}
						return attrPageData{Attrs: attrs, ModelRefs: names}, nil
					})
				// 搜索结果派生两排索引字母，切换字母时按钮不会自己消失。
				searched := ui.NewMemoFunc(func() []ModelAttr {
					return filterAttrs(data.Get().Attrs, query.Get())
				}, slices.Equal)
				nameLetters := ui.NewMemoFunc(func() []string {
					return attrInitials(searched.Get())
				}, slices.Equal)
				codeLetters := ui.NewMemoFunc(func() []string {
					return attrCodeInitials(searched.Get())
				}, slices.Equal)
				effectiveSel := effectiveIndexSelection(indexSel, nameLetters, codeLetters)
				// 类型选项来自已加载的数据、不随搜索变化：按钮行始终稳定，选中项失效时回落到“全部”。
				typeOptions := ui.NewMemoFunc(func() []string {
					return attrTypeOptions(data.Get().Attrs)
				}, slices.Equal)
				hasTypes := ui.NewMemo(func() bool { return len(typeOptions.Get()) > 0 })
				activeType := ui.NewMemoFunc(func() string {
					sel := typeSel.Get()
					if sel != "" && slices.Contains(typeOptions.Get(), sel) {
						return sel
					}
					return ""
				}, func(x, y string) bool { return x == y })
				// 类型筛选与搜索、索引叠加（AND）：索引两排互斥，类型是独立维度。
				filtered := ui.NewMemoFunc(func() []attrRow {
					out := filterByIndex(searched.Get(), effectiveSel.Get(),
						func(a ModelAttr) string { return a.Name },
						func(a ModelAttr) string { return a.Code })
					kind := activeType.Get()
					if kind == "" {
						return attrRows(out, data.Get().ModelRefs)
					}
					kept := make([]ModelAttr, 0, len(out))
					for _, a := range out {
						if attrMatchesType(a, kind) {
							kept = append(kept, a)
						}
					}
					return attrRows(kept, data.Get().ModelRefs)
				}, slices.Equal)
				hasItems := ui.NewMemo(func() bool { return len(filtered.Get()) > 0 })

				ui.Column().Style(contentCol).Children(func() {
					// 两排索引始终保留在结果条件块外：搜索无结果时字母按钮会临时消失，
					// 保留行框架与“全部”可让用户显式清除选择，也避免索引区随结果有无上下跳动。
					ui.Column().Style(modelIndexCol).Children(func() {
						modelIndexRow(indexDimName, "名称索引", "名称", nameLetters, indexSel, effectiveSel)
						modelIndexRow(indexDimCode, "编码索引", "编码", codeLetters, indexSel, effectiveSel)
						// 没有可筛选的类型时不显示这一行，避免留下只有“类型 全部”的空行。
						ui.Show(hasTypes, func() {
							attrTypeRow(typeOptions, typeSel, activeType)
						})
					})
					ui.Show(hasItems, func() {
						ui.GridView(filtered, func(row attrRow) int64 { return row.ID },
							func(row attrRow, _ ui.ListRow) { a.attrCard(p, row) }).
							CellSize(cardMinWidth, attrCardHeight).
							ItemLabel(func(row attrRow) string { return row.Name }).
							Label("属性列表").
							Style(
								s.Grow(1),
								s.Width(s.Fill),
								s.Gap(gridGap),
								s.MaxWidth(gridMaxWidth),
							)
					}, func() {
						ui.Text(func() string {
							switch {
							case query.Get() != "":
								return "没有匹配的属性"
							case activeType.Get() != "" || effectiveSel.Get().letter != "":
								return "没有符合当前筛选的属性"
							}
							return "暂无属性"
						}).Style(emptyText)
					})
				})
			})
		})
	})
}

// attrTypeRow 渲染字段类型筛选行：类型 + “全部” + 各类型标签。
// 选项包括 dwJavaType 的字段类型和 dwJavaType 之外追加的关联枚举、关联模型；
// 与索引行同一套样式与横向换行布局；类型内部单选互斥，再次点击已选类型可取消。
// 按钮的无障碍名称带“类型 ”前缀，与卡片上的类型标签区分。
func attrTypeRow(options *ui.Memo[[]string], selected *ui.Signal[string], active *ui.Memo[string]) {
	ui.Row().Style(indexRow, s.Align(s.Center)).Children(func() {
		ui.Text("类型").Style(hint)
		ui.Button("全部").
			Label("类型 全部").
			Style(indexBtn, s.When(func() bool { return active.Get() == "" }, indexActive)).
			OnClick(func() { selected.Set("") })
		ui.For(options, func(id string) string { return id }, func(id string) {
			label := attrTypeOptionLabel(id)
			ui.Button(label).
				Label("类型 "+label).
				Style(indexBtn, s.When(func() bool { return active.Get() == id }, indexActive)).
				OnClick(func() {
					if selected.Peek() == id {
						selected.Set("")
						return
					}
					selected.Set(id)
				})
		})
	})
}

// attrJoinLink 让关联模型名称看起来可点击：主题强调色、手型光标，悬停时加下划线。
var attrJoinLink = s.Of(
	s.TextColor(s.Palette.Accent),
	s.Cursor(s.CursorPointer),
	s.Hover(s.Underline(true)),
)

// attrCard 是一个模型属性卡片：名称、代码、类型、长度、默认值、关联与两行时间。
// 关联模型名称可点击，打开该模型的属性窗口（同一模型已有窗口时聚焦复用）。
func (a *app) attrCard(p Project, row attrRow) {
	code := row.Code
	if code == "" {
		code = "无编码"
	}
	ui.Box().Style(cardStyle).Children(func() {
		ui.Text(row.Name).Style(cardName)
		ui.Text(code).Style(cardCode, modelCardCode)
		ui.Divider()
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text("类型").Style(cardMeta)
			javaTypeTag(row.DwJavaType)
		})
		ui.Text("长度 " + attrValue(row.MaxLength)).Style(cardMeta)
		ui.Text("默认值 " + attrValue(row.DefaultValue)).Style(cardMeta)
		a.attrJoinLine(p, row)
		ui.Text("创建 " + formatTime(row.CreateTime)).Style(cardMeta)
		ui.Text("修改 " + formatTime(row.LastTime)).Style(cardMeta)
	})
}

// attrJoinLine 渲染关联描述：关联枚举显示枚举 ID；关联模型显示模型名称，
// 名称解析成功时用链接样式，点击打开该模型的属性窗口。
func (a *app) attrJoinLine(p Project, row attrRow) {
	if row.JoinType != "joinModel" || row.JoinName == "" {
		ui.Text(attrJoinText(row.ModelAttr, row.JoinName)).Style(cardMeta)
		return
	}
	m := Model{ID: row.JoinID, Name: row.JoinName, Code: row.JoinCode}
	// 整行“关联模型 名称”作为一个链接：名称过长时沿用卡片的单行省略，不会撑破卡片。
	ui.Text(attrJoinText(row.ModelAttr, row.JoinName)).
		Style(cardMeta, attrJoinLink).
		Label("打开模型 " + row.JoinName).
		OnClick(func() { a.openAttrs(p, m) })
}
