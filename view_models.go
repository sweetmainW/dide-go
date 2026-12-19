package main

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"dide-go/internal/logo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 模型卡片比项目卡片矮：没有底部的模型/枚举操作行，只放名称、编码、两行时间。
const modelCardHeight = 164

// modelHeaderTitle 限制窗口内标题宽度并超长省略，避免长项目名把搜索框挤没。
var modelHeaderTitle = s.Of(s.MaxWidth(360), s.SingleLine(true))

// 两排互斥索引的维度：名称（拼音）排或编码排。
const (
	indexDimName = "name"
	indexDimCode = "code"
)

// indexSelection 是两排互斥索引唯一的选中状态：dim 取 indexDimName/indexDimCode，
// letter 为选中的首字母；零值表示未选字母（即“全部”）。
type indexSelection struct {
	dim    string
	letter string
}

// effectiveIndexSelection 返回在当前搜索结果下仍生效的索引选择：
// 选中字母在对应索引排里还存在才生效，否则回落到“全部”。模型页与属性页共用。
func effectiveIndexSelection(
	sel *ui.Signal[indexSelection],
	nameLetters, codeLetters *ui.Memo[[]string],
) *ui.Memo[indexSelection] {
	return ui.NewMemoFunc(func() indexSelection {
		cur := sel.Get()
		switch cur.dim {
		case indexDimName:
			if cur.letter != "" && slices.Contains(nameLetters.Get(), cur.letter) {
				return cur
			}
		case indexDimCode:
			if cur.letter != "" && slices.Contains(codeLetters.Get(), cur.letter) {
				return cur
			}
		}
		return indexSelection{}
	}, func(x, y indexSelection) bool { return x == y })
}

// filterByIndex 按当前索引选择过滤列表：未选字母时原样返回，否则只保留
// 指定维度字段（名称或编码）首字母等于所选字母的项。模型页与属性页共用。
func filterByIndex[T any](items []T, sel indexSelection, name, code func(T) string) []T {
	if sel.letter == "" {
		return items
	}
	value := name
	if sel.dim == indexDimCode {
		value = code
	}
	out := make([]T, 0, len(items))
	for _, item := range items {
		if Initial(value(item)) == sel.letter {
			out = append(out, item)
		}
	}
	return out
}

// modelPageData 是模型页一次加载的数据：模型列表与其实际引用到的分组。
type modelPageData struct {
	Models []Model
	Groups []ModelGroup
}

// modelsView 是“项目名_模型”新窗口的内容：布局对齐项目列表页——
// 顶部为窗口标题与搜索框，其下是名称（拼音）、编码两排互斥的首字母索引条和模型卡片宫格。
// 每个窗口的搜索词与选中字母都是本视图内的局部状态，互不影响。
func (a *app) modelsView(p Project) {
	query := ui.NewSignal("")
	indexSel := ui.NewSignal(indexSelection{})
	// groupSel 是分组筛选选中的分组 ID（十进制字符串），"" 表示全部。
	groupSel := ui.NewSignal("")

	// 模型窗口是独立窗口、自带一套渲染引擎，必须和主窗口一样装上应用主题并画同样的
	// 背景图形；否则会退回 MyGo 默认外观，强调色、底色、卡片与边框色都和项目页不一致。
	applyTheme()
	ui.Column().Style(projectsPage).Draw(drawBackground).Children(func() {
		// 顶部：标志、“项目名_模型”标题、搜索框。
		ui.Row().Style(headerRow).Children(func() {
			ui.Box().Style(s.Width(30), s.Height(30), s.Radius(7)).
				Draw(func(painter *ui.Painter, r ui.Rect) { logo.Draw(painter, r, 7) })
			ui.Text(modelWindowTitle(p)).Style(appTitle, modelHeaderTitle)
			ui.SearchField(query).
				Placeholder("搜索模型名称或编码").
				Label("搜索模型").
				Style(s.Grow(1), s.MinWidth(0))
		})

		ui.Loading(func() {
			busyRow("正在加载模型…")
		}, func() {
			ui.Errored(func(err error, reset func()) {
				ui.Column().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text(err.Error()).Style(errText)
					ui.Button("重试").OnClick(reset)
				})
			}, func() {
				st := a.getStore()
				// 模型与分组一起加载：分组由本项目模型实际使用的 dwModelGroup 反查，
				// 两者成对返回，避免分组行与列表不同步。
				data := ui.NewAsync[struct{}, modelPageData](nil,
					func(ctx context.Context, _ struct{}) (modelPageData, error) {
						if st == nil {
							return modelPageData{}, errors.New("数据库未连接，请重新登录")
						}
						models, err := st.Models(ctx, p.ID)
						if err != nil {
							return modelPageData{}, err
						}
						groups, err := st.ModelGroups(ctx, modelGroupIDs(models))
						if err != nil {
							return modelPageData{}, err
						}
						return modelPageData{Models: models, Groups: groups}, nil
					})
				// 搜索结果派生两排索引字母，切换字母时按钮不会自己消失。
				searched := ui.NewMemoFunc(func() []Model {
					return filterModels(data.Get().Models, query.Get())
				}, slices.Equal)
				nameLetters := ui.NewMemoFunc(func() []string {
					return modelInitials(searched.Get())
				}, slices.Equal)
				codeLetters := ui.NewMemoFunc(func() []string {
					return modelCodeInitials(searched.Get())
				}, slices.Equal)
				groups := ui.NewMemoFunc(func() []ModelGroup {
					return data.Get().Groups
				}, slices.Equal)
				hasGroups := ui.NewMemo(func() bool { return len(groups.Get()) > 0 })
				// 分组来自数据库、不随搜索变化：行始终稳定，选中项失效时回落到“全部”。
				activeGroup := ui.NewMemoFunc(func() string {
					sel := groupSel.Get()
					if sel == "" {
						return ""
					}
					for _, g := range groups.Get() {
						if strconv.FormatInt(g.ID, 10) == sel {
							return sel
						}
					}
					return ""
				}, func(x, y string) bool { return x == y })
				// 选中项在当前搜索结果的对应索引排里仍存在才生效，否则回落到“全部”。
				effectiveSel := effectiveIndexSelection(indexSel, nameLetters, codeLetters)
				// 分组、索引、搜索三个条件叠加（AND）：索引两排互斥，分组是独立维度。
				filtered := ui.NewMemoFunc(func() []Model {
					all := searched.Get()
					group := activeGroup.Get()
					if group != "" {
						kept := make([]Model, 0, len(all))
						for _, m := range all {
							if m.DwModelGroup == group {
								kept = append(kept, m)
							}
						}
						all = kept
					}
					return filterByIndex(all, effectiveSel.Get(),
						func(m Model) string { return m.Name },
						func(m Model) string { return m.Code })
				}, slices.Equal)
				hasItems := ui.NewMemo(func() bool { return len(filtered.Get()) > 0 })

				ui.Column().Style(contentCol).Children(func() {
					// 两排索引始终保留在结果条件块外：搜索无结果时字母按钮会临时消失，
					// 保留行框架与“全部”可让用户显式清除选择，也避免索引区随结果有无上下跳动。
					ui.Column().Style(modelIndexCol).Children(func() {
						modelIndexRow(indexDimName, "名称索引", "名称", nameLetters, indexSel, effectiveSel)
						modelIndexRow(indexDimCode, "编码索引", "编码", codeLetters, indexSel, effectiveSel)
						// 没有分组时不显示这一行，避免留下只有“分组 全部”的空行。
						ui.Show(hasGroups, func() {
							modelGroupRow(groups, groupSel, activeGroup)
						})
					})
					ui.Show(hasItems, func() {
						ui.GridView(filtered, func(m Model) int64 { return m.ID },
							func(m Model, _ ui.ListRow) { a.modelCard(p, m) }).
							CellSize(cardMinWidth, modelCardHeight).
							ItemLabel(func(m Model) string { return m.Name }).
							Label("模型列表").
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
								return "没有匹配的模型"
							case activeGroup.Get() != "" || effectiveSel.Get().letter != "":
								return "没有符合当前筛选的模型"
							}
							return "暂无模型"
						}).Style(emptyText)
					})
				})
			})
		})
	})
}

// modelCard 是一个模型卡片：名称、编码、创建与修改时间；点击卡片打开该模型的属性窗口。
// dwModelGroup 是模型分组 ID，预留后续分组功能，当前不展示。
func (a *app) modelCard(p Project, m Model) {
	open := func() { a.openAttrs(p, m) }
	code := m.Code
	if code == "" {
		code = "无编码"
	}
	ui.Box().Style(cardStyle).OnClick(open).Children(func() {
		// 名称与编码自身可点击：它们带双击复制处理器，按下的目标不是卡片，
		// 需要各自转发一次点击，卡片其余空白处则交给卡片本身。
		ui.Text(m.Name).Style(cardName).
			OnClick(open).
			OnPointer(copyTextOnDoubleClick(m.Name))
		codeText := ui.Text(code).Style(cardCode, modelCardCode).OnClick(open)
		if m.Code != "" {
			// 占位文案“无编码”不是真实数据，双击不复制。
			codeText.OnPointer(copyTextOnDoubleClick(m.Code))
		}
		ui.Divider()
		ui.Text("创建 " + formatTime(m.CreateTime)).Style(cardMeta)
		ui.Text("修改 " + formatTime(m.LastTime)).Style(cardMeta)
	})
}

// copyTextOnDoubleClick 返回一个指针处理器：同一位置的第二次按下（MyGo 记为 Clicks≥2）
// 时把 text 写入剪贴板，并弹一个窗口内的小提示；单击不复制，避免误触。
// 用于模型卡片的名称与编码。
func copyTextOnDoubleClick(text string) func(ui.PointerEvent) {
	return func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks >= 2 {
			c := ui.Current()
			c.Clipboard().SetText(text)
			c.Toast("已复制：" + text)
		}
	}
}

// modelCardCode 只在共享的 cardCode 上放大字号：编码是模型卡片的主要识别信息。
// 颜色、单行省略等仍沿用 cardCode，避免模型页与项目页的配色分叉。
var modelCardCode = s.Of(s.FontSize(15))

// modelIndexCol 把名称、编码两排索引收紧成一组（排间距小于索引组与宫格的间距）。
var modelIndexCol = s.Of(s.Width(s.Fill), s.Gap(6))

// modelGroupRow 渲染模型分组筛选行：分组 + “全部” + 各分组名。
// 与索引行同一套样式与横向换行布局；分组内部单选互斥，再次点击已选分组可取消。
// 按钮的无障碍名称带“分组 ”前缀，与索引行的同名字母区分。
func modelGroupRow(groups *ui.Memo[[]ModelGroup], selected *ui.Signal[string], active *ui.Memo[string]) {
	ui.Row().Style(indexRow, s.Align(s.Center)).Children(func() {
		ui.Text("分组").Style(hint)
		ui.Button("全部").
			Label("分组 全部").
			Style(indexBtn, s.When(func() bool { return active.Get() == "" }, indexActive)).
			OnClick(func() { selected.Set("") })
		ui.For(groups, func(g ModelGroup) string { return strconv.FormatInt(g.ID, 10) }, func(g ModelGroup) {
			id := strconv.FormatInt(g.ID, 10)
			ui.Button(g.Name).
				Label("分组 "+g.Name).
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

// modelIndexRow 渲染模型页的一排首字母索引：行标签 + “全部” + 字母按钮。
// 两排索引互斥：同一时刻最多只有一排的一个字母生效——点击本排字母会把唯一的 indexSelection
// 整体替换为当前维度，另一排的选中随之清除；再次点击已选字母或点击任意一排的“全部”都会清空选择。
// a11yPrefix 用作按钮的无障碍名称前缀（如“名称索引 B”“编码索引 B”）：两排存在同名字母，
// 可见文本保持简洁的单字母，无障碍名称保持唯一，便于读屏软件与自动化测试精确定位。
func modelIndexRow(
	dim, a11yPrefix, caption string,
	letters *ui.Memo[[]string],
	selected *ui.Signal[indexSelection],
	effective *ui.Memo[indexSelection],
) {
	ui.Row().Style(indexRow, s.Align(s.Center)).Children(func() {
		ui.Text(caption).Style(hint)
		ui.Button("全部").
			Label(a11yPrefix+" 全部").
			Style(indexBtn, s.When(func() bool { return effective.Get().letter == "" }, indexActive)).
			OnClick(func() { selected.Set(indexSelection{}) })
		ui.For(letters, func(l string) string { return l }, func(l string) {
			ui.Button(l).
				Label(a11yPrefix+" "+l).
				Style(indexBtn, s.When(func() bool {
					cur := effective.Get()
					return cur.dim == dim && cur.letter == l
				}, indexActive)).
				OnClick(func() {
					cur := selected.Peek()
					if cur.dim == dim && cur.letter == l {
						selected.Set(indexSelection{})
						return
					}
					selected.Set(indexSelection{dim: dim, letter: l})
				})
		})
	})
}
