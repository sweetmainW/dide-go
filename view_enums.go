package main

import (
	"context"
	"errors"
	"slices"

	"dide-go/internal/logo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 枚举卡片与模型卡片同一套布局：名称、编码、分隔线与两行时间。
const enumCardHeight = modelCardHeight

// enumsView 是“项目名_枚举”新窗口的内容：布局对齐模型列表页——
// 顶部为窗口标题与搜索框，其下是名称（拼音）、编码两排互斥的首字母索引条和枚举卡片宫格。
// 每个窗口的搜索词与选中字母都是本视图内的局部状态，互不影响。
func (a *app) enumsView(p Project) {
	query := ui.NewSignal("")
	indexSel := ui.NewSignal(indexSelection{})

	applyTheme()
	ui.Column().Style(projectsPage).Draw(drawBackground).Children(func() {
		// 顶部：标志、“项目名_枚举”标题、搜索框。
		ui.Row().Style(headerRow).Children(func() {
			ui.Box().Style(s.Width(30), s.Height(30), s.Radius(7)).
				Draw(func(painter *ui.Painter, r ui.Rect) { logo.Draw(painter, r, 7) })
			ui.Text(enumWindowTitle(p)).Style(appTitle, modelHeaderTitle)
			ui.SearchField(query).
				Placeholder("搜索枚举名称或代码").
				Label("搜索枚举").
				Style(s.Grow(1), s.MinWidth(0))
		})

		ui.Loading(func() {
			busyRow("正在加载枚举…")
		}, func() {
			ui.Errored(func(err error, reset func()) {
				ui.Column().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text(err.Error()).Style(errText)
					ui.Button("重试").OnClick(reset)
				})
			}, func() {
				st := a.getStore()
				enums := ui.NewAsync[struct{}, []Enum](nil,
					func(ctx context.Context, _ struct{}) ([]Enum, error) {
						if st == nil {
							return nil, errors.New("数据库未连接，请重新登录")
						}
						return st.Enums(ctx, p.ID)
					})
				// 搜索结果派生两排索引字母，切换字母时按钮不会自己消失。
				searched := ui.NewMemoFunc(func() []Enum {
					return filterEnums(enums.Get(), query.Get())
				}, slices.Equal)
				nameLetters := ui.NewMemoFunc(func() []string {
					return enumInitials(searched.Get())
				}, slices.Equal)
				codeLetters := ui.NewMemoFunc(func() []string {
					return enumCodeInitials(searched.Get())
				}, slices.Equal)
				// 选中项在当前搜索结果的对应索引排里仍存在才生效，否则回落到“全部”。
				effectiveSel := effectiveIndexSelection(indexSel, nameLetters, codeLetters)
				filtered := ui.NewMemoFunc(func() []Enum {
					return filterByIndex(searched.Get(), effectiveSel.Get(),
						func(e Enum) string { return e.Name },
						func(e Enum) string { return e.Code })
				}, slices.Equal)
				hasItems := ui.NewMemo(func() bool { return len(filtered.Get()) > 0 })

				ui.Column().Style(contentCol).Children(func() {
					// 两排索引始终保留在结果条件块外：搜索无结果时字母按钮会临时消失，
					// 保留行框架与“全部”可让用户显式清除选择，也避免索引区随结果有无上下跳动。
					ui.Column().Style(modelIndexCol).Children(func() {
						modelIndexRow(indexDimName, "名称索引", "名称", nameLetters, indexSel, effectiveSel)
						modelIndexRow(indexDimCode, "编码索引", "编码", codeLetters, indexSel, effectiveSel)
					})
					ui.Show(hasItems, func() {
						ui.GridView(filtered, func(e Enum) int64 { return e.ID },
							func(e Enum, _ ui.ListRow) { a.enumCard(p, e) }).
							CellSize(cardMinWidth, enumCardHeight).
							ItemLabel(func(e Enum) string { return e.Name }).
							Label("枚举列表").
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
								return "没有匹配的枚举"
							case effectiveSel.Get().letter != "":
								return "没有符合当前筛选的枚举"
							}
							return "暂无枚举"
						}).Style(emptyText)
					})
				})
			})
		})
	})
}

// enumCard 是一个枚举卡片：名称、编码、创建与修改时间；点击卡片打开该枚举的属性窗口。
func (a *app) enumCard(p Project, e Enum) {
	open := func() { a.openEnumAttrs(p, e) }
	code := e.Code
	if code == "" {
		code = "无编码"
	}
	ui.Box().Style(cardStyle).OnClick(open).Children(func() {
		ui.Text(e.Name).Style(cardName)
		ui.Text(code).Style(cardCode, modelCardCode)
		ui.Divider()
		ui.Text("创建 " + formatTime(e.CreateTime)).Style(cardMeta)
		ui.Text("修改 " + formatTime(e.LastTime)).Style(cardMeta)
	})
}
