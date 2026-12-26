package main

import (
	"context"
	"errors"
	"slices"

	"dide-go/internal/logo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 宫格尺寸：单排最多 6 个卡片。
// 列数由“单元格最小宽”决定（能塞下几列就几列），所以宫格还要限一个最大宽度，
// 宽屏下才不会超过 6 列：6×300 + 5×12 = 1860。
const (
	gridGap      = 12
	cardMinWidth = 300
	// 高度要装下：名称、编码、分隔线、两行时间、以及底部的模型/枚举行，
	// 外加上下各 16 的内边距。
	cardHeight   = 210
	gridMaxWidth = 6*cardMinWidth + 5*gridGap
)

// 项目页样式。
var (
	projectsPage = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20, 20, 12), s.Gap(16), s.Align(s.Center))
	headerRow    = s.Of(s.Width(s.Fill), s.MaxWidth(gridMaxWidth), s.Padding(0, gridGap), s.Gap(12), s.Align(s.Center))
	indexRow     = s.Of(s.Width(s.Fill), s.MaxWidth(gridMaxWidth), s.Padding(0, gridGap), s.Gap(6), s.Wrap(true))
	indexBtn     = s.Of(
		s.MinWidth(26), s.Height(26), s.Padding(0, 8),
		s.FontSize(13), s.Radius(4), s.BorderWidth(0),
		s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.TextColor(s.Palette.Text), s.Background(s.Palette.SurfacePressed)),
		s.Align(s.Center), s.Justify(s.Center),
	)
	// 当前选中的索引字母。
	indexActive = s.Of(
		s.Background(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.FontWeight(s.Semibold),
		s.Hover(s.Background(s.Palette.AccentHover), s.TextColor(s.Palette.AccentText)),
		s.Pressed(s.Background(s.Palette.AccentPressed)),
	)
	contentCol = s.Of(
		s.Width(s.Fill), s.Grow(1), s.Gap(4), s.MinHeight(0),
		s.Justify(s.Center), // 上下居中（空状态）
		s.Align(s.Center),   // 水平居中：宫格超过最大宽度时不至于贴左
	)
	cardStyle = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(6), s.Padding(16), s.Gap(9),
		// 保持边框宽度不变，悬停时文字不会移位。
		s.Hover(s.BorderColor(s.Palette.Accent)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
	)
	cardName = s.Of(
		s.FontSize(16), s.FontWeight(s.Semibold), s.SingleLine(true),
	)
	cardCode = s.Of(s.FontSize(14), s.TextColor(s.Palette.Accent), s.SingleLine(true))
	cardMeta = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	// 卡片底部的操作行：模型、枚举 并排，各占一半宽度。
	cardActions = s.Of(
		s.Width(s.Fill), s.Gap(8),
		s.Align(s.Stretch),
	)
	cardActionBtn = s.Of(
		s.Grow(1), s.MinWidth(0), s.Height(30),
		s.FontSize(13), s.LetterSpacing(1), s.Padding(0, 6),
		s.Background(s.Palette.Background),
		s.Hover(s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Accent)),
		s.Align(s.Center), s.Justify(s.Center),
	)
	emptyText = s.Of(
		s.Padding(40), s.Align(s.Center), s.Justify(s.Center),
		s.FontSize(14), s.TextColor(s.Palette.TextMuted),
	)
)

// projectsView 是登录后的主页面：顶部搜索框、单字母索引条和项目卡片宫格。
func (a *app) projectsView() {
	ui.Column().Style(projectsPage).Children(func() {
		// 顶部：标志、标题、搜索框、当前用户和操作。
		ui.Row().Style(headerRow).Children(func() {
			logo.Mark(28)
			ui.Text("DIDE-GO").Style(appTitle, s.TextColor(s.Palette.Accent))
			ui.SearchField(a.query).
				Placeholder("搜索项目名称或编码").
				Label("搜索项目").
				Style(s.Grow(1), s.MinWidth(0))
			ui.Text(func() string {
				if u := a.user.Get(); u != nil {
					return u.Name
				}
				return ""
			}).Style(hint)
			ui.Button("设置").OnClick(func() { a.gotoSettings(pageProjects) })
			ui.Button("退出").OnClick(func() { a.logout() })
		})

		ui.Loading(func() {
			busyRow("正在加载项目…")
		}, func() {
			ui.Errored(func(err error, reset func()) {
				ui.Column().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text(err.Error()).Style(errText)
					ui.Button("重试").OnClick(reset)
				})
			}, func() {
				st := a.getStore()
				projects := ui.NewAsync[struct{}, []Project](nil,
					func(ctx context.Context, _ struct{}) ([]Project, error) {
						if st == nil {
							return nil, errors.New("数据库未连接，请重新登录")
						}
						return st.Projects(ctx)
					})
				// 搜索结果（与索引筛选无关），索引条的字母由它派生，
				// 这样切换字母时按钮不会自己消失。
				searched := ui.NewMemoFunc(func() []Project {
					return filterProjects(projects.Get(), a.query.Get())
				}, slices.Equal)
				letters := ui.NewMemoFunc(func() []string {
					return initialsOf(searched.Get())
				}, slices.Equal)
				// 生效的索引：所选字母在本次搜索结果里还存在才用，否则回落到全部。
				active := ui.NewMemoFunc(func() string {
					l := a.letter.Get()
					if l != "" && !slices.Contains(letters.Get(), l) {
						return ""
					}
					return l
				}, func(x, y string) bool { return x == y })
				filtered := ui.NewMemoFunc(func() []Project {
					all := searched.Get()
					l := active.Get()
					if l == "" {
						return all
					}
					out := make([]Project, 0, len(all))
					for _, p := range all {
						if Initial(p.Name) == l {
							out = append(out, p)
						}
					}
					return out
				}, slices.Equal)
				hasItems := ui.NewMemo(func() bool { return len(filtered.Get()) > 0 })

				ui.Column().Style(contentCol).Children(func() {
					ui.Show(hasItems, func() {
						// 索引导航：只展示所选字母对应的项目，再点一次或点“全部”恢复。
						ui.Row().Style(indexRow).Children(func() {
							ui.Button("全部").
								Style(indexBtn, s.When(func() bool { return active.Get() == "" }, indexActive)).
								OnClick(func() { a.letter.Set("") })
							ui.For(letters, func(l string) string { return l }, func(l string) {
								ui.Button(l).
									Style(indexBtn, s.When(func() bool { return active.Get() == l }, indexActive)).
									OnClick(func() {
										if a.letter.Peek() == l {
											a.letter.Set("")
										} else {
											a.letter.Set(l)
										}
									})
							})
						})
						ui.GridView(filtered, func(p Project) int64 { return p.ID },
							func(p Project, _ ui.ListRow) { a.projectCard(p) }).
							CellSize(cardMinWidth, cardHeight).
							ItemLabel(func(p Project) string { return p.Name }).
							Label("项目列表").
							Style(
								s.Grow(1),       // 占满剩余高度
								s.Width(s.Fill), // 宽度撑满（宫格要拿到宽度才能算列数）
								s.Gap(gridGap),
								s.MaxWidth(gridMaxWidth), // 最多 6 列，超出时由父级居中
							)
					}, func() {
						ui.Text(func() string {
							if a.query.Get() != "" {
								return "没有匹配的项目"
							}
							return "暂无项目"
						}).Style(emptyText)
					})
				})
			})
		})
	})
}

// projectCard 是一个项目卡片：名称、编码、创建与修改时间，底部是模型/枚举操作。
func (a *app) projectCard(p Project) {
	code := p.Code
	if code == "" {
		code = "无编码"
	}
	ui.Box().Style(cardStyle).Children(func() {
		ui.Text(p.Name).Style(cardName)
		ui.Text(code).Style(cardCode)
		ui.Divider()
		ui.Text("创建 " + formatTime(p.CreateTime)).Style(cardMeta)
		ui.Text("修改 " + formatTime(p.LastTime)).Style(cardMeta)
		// 底部：模型、枚举 两个按钮水平并排，压到卡片下沿。
		ui.Spacer()
		ui.Row().Style(cardActions).Children(func() {
			// 标签用无空格的“模型”，保证无障碍名/测试查找与需求文案一致；
			// 视觉上的宽松间距由 cardActionBtn 的字间距负责。
			ui.Button("模型").Style(cardActionBtn).OnClick(func() {
				a.openModels(p)
			})
			ui.Button("枚举").Style(cardActionBtn).OnClick(func() {
				a.openEnums(p)
			})
		})
	})
}
