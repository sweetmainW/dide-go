package main

import (
	"context"
	"errors"
	"slices"
	"strings"

	"dide-go/internal/logo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/colornames"
)

// 枚举属性卡片比枚举卡片高：除名称、编码与两行时间外，还要展示排序号与颜色。
const enumAttrCardHeight = 226

// colorSwatch 是颜色值前的小色块：与卡片同色边框，浅色/深色主题下都能分辨边界。
var colorSwatch = s.Of(
	s.Width(16), s.Height(16), s.Radius(4),
	s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.NoShrink(true),
)

// cssColor 解析 CSS 颜色：支持 #rgb/#rgba/#rrggbb/#rrggbbaa、省略 # 的十六进制
// 以及 CSS 颜色名（如 yellow）。无法识别时返回 false，调用方只展示原始文本。
func cssColor(value string) (s.Color, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return s.Color{}, false
	}
	if strings.HasPrefix(v, "#") {
		c, err := s.ParseHex(v)
		return c, err == nil
	}
	if rgba, ok := colornames.Map[strings.ToLower(v)]; ok {
		return s.RGBA(rgba.R, rgba.G, rgba.B, float32(rgba.A)/255), true
	}
	c, err := s.ParseHex(v)
	return c, err == nil
}

// enumAttrsView 是“项目名_枚举名(编码)”新窗口的内容：布局对齐模型属性页——
// 顶部为窗口标题与搜索框，其下直接是枚举属性卡片宫格。
// 枚举属性没有分组、类型等筛选维度，因此没有索引条，只保留搜索。
func (a *app) enumAttrsView(p Project, e Enum) {
	query := ui.NewSignal("")

	applyTheme()
	ui.Column().Style(projectsPage).Draw(drawBackground).Children(func() {
		// 顶部：标志、“项目名_枚举名(编码)”标题、搜索框。
		ui.Row().Style(headerRow).Children(func() {
			ui.Box().Style(s.Width(30), s.Height(30), s.Radius(7)).
				Draw(func(painter *ui.Painter, r ui.Rect) { logo.Draw(painter, r, 7) })
			title := enumAttrWindowTitle(p, e)
			ui.Text(title).Style(appTitle, modelHeaderTitle).
				OnPointer(copyTextOnDoubleClick(title))
			ui.SearchField(query).
				Placeholder("搜索枚举属性名称或代码").
				Label("搜索枚举属性").
				Style(s.Grow(1), s.MinWidth(0))
		})

		ui.Loading(func() {
			busyRow("正在加载枚举属性…")
		}, func() {
			ui.Errored(func(err error, reset func()) {
				ui.Column().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text(err.Error()).Style(errText)
					ui.Button("重试").OnClick(reset)
				})
			}, func() {
				st := a.getStore()
				attrs := ui.NewAsync[struct{}, []EnumAttr](nil,
					func(ctx context.Context, _ struct{}) ([]EnumAttr, error) {
						if st == nil {
							return nil, errors.New("数据库未连接，请重新登录")
						}
						return st.EnumAttrs(ctx, e.ID)
					})
				filtered := ui.NewMemoFunc(func() []EnumAttr {
					return filterEnumAttrs(attrs.Get(), query.Get())
				}, slices.Equal)
				hasItems := ui.NewMemo(func() bool { return len(filtered.Get()) > 0 })

				ui.Column().Style(contentCol).Children(func() {
					ui.Show(hasItems, func() {
						ui.GridView(filtered, func(row EnumAttr) int64 { return row.ID },
							func(row EnumAttr, _ ui.ListRow) { enumAttrCard(row) }).
							CellSize(cardMinWidth, enumAttrCardHeight).
							ItemLabel(func(row EnumAttr) string { return row.Name }).
							Label("枚举属性列表").
							Style(
								s.Grow(1),
								s.Width(s.Fill),
								s.Gap(gridGap),
								s.MaxWidth(gridMaxWidth),
							)
					}, func() {
						ui.Text(func() string {
							if query.Get() != "" {
								return "没有匹配的枚举属性"
							}
							return "暂无枚举属性"
						}).Style(emptyText)
					})
				})
			})
		})
	})
}

// enumAttrCard 是一个枚举属性卡片：名称、代码、排序号、颜色与两行时间。
// 名称、代码与颜色支持双击复制；颜色按 CSS 颜色解析后画出色块，无法识别时只展示原始文本。
func enumAttrCard(row EnumAttr) {
	code := row.Code
	if code == "" {
		code = "无编码"
	}
	ui.Box().Style(cardStyle).Children(func() {
		ui.Text(row.Name).Style(cardName).
			OnPointer(copyTextOnDoubleClick(row.Name))
		codeText := ui.Text(code).Style(cardCode, modelCardCode)
		if row.Code != "" {
			// 占位文案“无编码”不是真实数据，双击不复制。
			codeText.OnPointer(copyTextOnDoubleClick(row.Code))
		}
		ui.Divider()
		ui.Text("排序号 " + attrValue(row.SortNo)).Style(cardMeta)
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text("颜色").Style(cardMeta)
			if c, ok := cssColor(row.ColorValue); ok {
				ui.Box().Style(colorSwatch, s.Background(c))
			}
			colorText := ui.Text(attrValue(row.ColorValue)).Style(cardMeta)
			if strings.TrimSpace(row.ColorValue) != "" {
				colorText.OnPointer(copyTextOnDoubleClick(row.ColorValue))
			}
		})
		ui.Text("创建 " + formatTime(row.CreateTime)).Style(cardMeta)
		ui.Text("修改 " + formatTime(row.LastTime)).Style(cardMeta)
	})
}
