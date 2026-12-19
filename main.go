package main

import (
	"context"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// app 是整个应用的状态：页面、配置表单、登录表单和当前数据库连接。
type app struct {
	page *ui.Signal[Page]

	// 设置页
	cfgHost     *ui.Signal[string]
	cfgDatabase *ui.Signal[string]
	cfgUser     *ui.Signal[string]
	cfgPassword *ui.Signal[string]
	cfgErr      *ui.Signal[string]
	cfgOk       *ui.Signal[string]
	cfgBusy     *ui.Signal[bool]
	hasConfig   *ui.Signal[bool]
	// settingsReturn 是设置页“返回”要去的页面。
	settingsReturn *ui.Signal[Page]

	// 登录页
	userName  *ui.Signal[string]
	password  *ui.Signal[string]
	remember  *ui.Signal[bool]
	loginErr  *ui.Signal[string]
	loggingIn *ui.Signal[bool]

	// 项目页
	user   *ui.Signal[*User]
	query  *ui.Signal[string]
	letter *ui.Signal[string] // 索引导航选中的字母，"" 表示全部

	// 运行时
	mu       sync.RWMutex
	st       store
	cfgStore *ConfigStore
	// openStore 可在测试中替换。
	openStore func(Config) (store, error)

	// 模型窗口：openModels 默认打开真实原生窗口，测试可替换成记录回调。
	openModels func(p Project)
	// modelWins 按项目 ID 记录已打开的模型窗口，避免同一项目重复开窗。
	// 只在主线程（按钮回调、窗口关闭回调）访问，无需加锁。
	modelWins map[int64]*mygo.Window

	// 属性窗口：openAttrs 默认打开真实原生窗口，测试可替换成记录回调。
	openAttrs func(p Project, m Model)
	// attrWins 按模型 ID 记录已打开的属性窗口，避免同一模型重复开窗。
	attrWins map[int64]*mygo.Window

	// 枚举窗口：openEnums 默认打开真实原生窗口，测试可替换成记录回调。
	openEnums func(p Project)
	// enumWins 按项目 ID 记录已打开的枚举窗口，避免同一项目重复开窗。
	enumWins map[int64]*mygo.Window

	// 枚举属性窗口：openEnumAttrs 默认打开真实原生窗口，测试可替换成记录回调。
	openEnumAttrs func(p Project, e Enum)
	// enumAttrWins 按枚举 ID 记录已打开的枚举属性窗口，避免同一枚举重复开窗。
	enumAttrWins map[int64]*mygo.Window
}

func newApp() *app {
	a := &app{
		page:           ui.NewSignal(pageSettings),
		cfgHost:        ui.NewSignal(""),
		cfgDatabase:    ui.NewSignal(""),
		cfgUser:        ui.NewSignal(""),
		cfgPassword:    ui.NewSignal(""),
		cfgErr:         ui.NewSignal(""),
		cfgOk:          ui.NewSignal(""),
		cfgBusy:        ui.NewSignal(false),
		hasConfig:      ui.NewSignal(false),
		settingsReturn: ui.NewSignal(pageLogin),
		userName:       ui.NewSignal(""),
		password:       ui.NewSignal(""),
		remember:       ui.NewSignal(false),
		loginErr:       ui.NewSignal(""),
		loggingIn:      ui.NewSignal(false),
		user:           ui.NewSignal[*User](nil),
		query:          ui.NewSignal(""),
		letter:         ui.NewSignal(""),
		openStore:      openStore,
		modelWins:      map[int64]*mygo.Window{},
		attrWins:       map[int64]*mygo.Window{},
		enumWins:       map[int64]*mygo.Window{},
		enumAttrWins:   map[int64]*mygo.Window{},
	}
	a.openModels = a.openModelsWindow
	a.openAttrs = a.openAttrsWindow
	a.openEnums = a.openEnumsWindow
	a.openEnumAttrs = a.openEnumAttrsWindow
	return a
}

// modelWindowTitle 返回模型窗口标题：项目名_模型。
func modelWindowTitle(p Project) string { return p.Name + "_模型" }

// enumWindowTitle 返回枚举窗口标题：项目名_枚举。
func enumWindowTitle(p Project) string { return p.Name + "_枚举" }

// enumAttrWindowTitle 返回枚举属性窗口标题：项目名_枚举名(枚举编码)；
// 枚举没有编码时省略括号部分，与模型属性窗口一致。编码含空格时只取实际内容判断。
func enumAttrWindowTitle(p Project, e Enum) string {
	title := p.Name + "_" + e.Name
	if code := strings.TrimSpace(e.Code); code != "" {
		title += "(" + code + ")"
	}
	return title
}

// attrWindowTitle 返回属性窗口标题：项目名_模型名(模型编码)；模型没有编码时省略括号部分。
func attrWindowTitle(p Project, m Model) string {
	title := p.Name + "_" + m.Name
	if code := strings.TrimSpace(m.Code); code != "" {
		title += "(" + code + ")"
	}
	return title
}

// openModelsWindow 为指定项目打开（或聚焦已有的）模型列表窗口。
// 必须在主线程的点击回调中调用：mygo.NewWindow 需要 App 已就绪。
func (a *app) openModelsWindow(p Project) {
	if w := a.modelWins[p.ID]; w != nil && !w.IsDestroyed() {
		w.Show()
		w.Focus()
		return
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     modelWindowTitle(p),
		Width:     1120,
		Height:    760,
		MinWidth:  860,
		MinHeight: 560,
		// 每个项目记忆各自的窗口尺寸/位置。
		StateKey: "models-" + strconv.FormatInt(p.ID, 10),
		Content:  ui.View(func() { a.modelsView(p) }),
	})
	a.modelWins[p.ID] = w
	w.OnClosed(func() {
		if a.modelWins[p.ID] == w {
			delete(a.modelWins, p.ID)
		}
	})
}

// openAttrsWindow 为指定模型打开（或聚焦已有的）字段属性窗口。
// 必须在主线程的点击回调中调用：mygo.NewWindow 需要 App 已就绪。
func (a *app) openAttrsWindow(p Project, m Model) {
	if w := a.attrWins[m.ID]; w != nil && !w.IsDestroyed() {
		w.Show()
		w.Focus()
		return
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     attrWindowTitle(p, m),
		Width:     1120,
		Height:    760,
		MinWidth:  860,
		MinHeight: 560,
		// 每个模型记忆各自属性窗口的尺寸/位置。
		StateKey: "attrs-" + strconv.FormatInt(m.ID, 10),
		Content:  ui.View(func() { a.attrsView(p, m) }),
	})
	a.attrWins[m.ID] = w
	w.OnClosed(func() {
		if a.attrWins[m.ID] == w {
			delete(a.attrWins, m.ID)
		}
	})
}

// openEnumsWindow 为指定项目打开（或聚焦已有的）枚举列表窗口。
// 必须在主线程的点击回调中调用：mygo.NewWindow 需要 App 已就绪。
func (a *app) openEnumsWindow(p Project) {
	if w := a.enumWins[p.ID]; w != nil && !w.IsDestroyed() {
		w.Show()
		w.Focus()
		return
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     enumWindowTitle(p),
		Width:     1120,
		Height:    760,
		MinWidth:  860,
		MinHeight: 560,
		// 每个项目记忆各自枚举窗口的尺寸/位置。
		StateKey: "enums-" + strconv.FormatInt(p.ID, 10),
		Content:  ui.View(func() { a.enumsView(p) }),
	})
	a.enumWins[p.ID] = w
	w.OnClosed(func() {
		if a.enumWins[p.ID] == w {
			delete(a.enumWins, p.ID)
		}
	})
}

// openEnumAttrsWindow 为指定枚举打开（或聚焦已有的）取值属性窗口。
// 必须在主线程的点击回调中调用：mygo.NewWindow 需要 App 已就绪。
func (a *app) openEnumAttrsWindow(p Project, e Enum) {
	if w := a.enumAttrWins[e.ID]; w != nil && !w.IsDestroyed() {
		w.Show()
		w.Focus()
		return
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     enumAttrWindowTitle(p, e),
		Width:     1120,
		Height:    760,
		MinWidth:  860,
		MinHeight: 560,
		// 每个枚举记忆各自属性窗口的尺寸/位置。
		StateKey: "enumAttrs-" + strconv.FormatInt(e.ID, 10),
		Content:  ui.View(func() { a.enumAttrsView(p, e) }),
	})
	a.enumAttrWins[e.ID] = w
	w.OnClosed(func() {
		if a.enumAttrWins[e.ID] == w {
			delete(a.enumAttrWins, e.ID)
		}
	})
}

// loadStartup 在开窗前读取本地配置：有配置就进入登录页，没有就停在设置页。
// 返回的错误展示在设置页上。
func (a *app) loadStartup() error {
	cs := a.cfgStore
	if cs == nil {
		created, err := NewConfigStore()
		if err != nil {
			return err
		}
		cs = created
		a.cfgStore = cs
	}
	cfg, err := cs.Load()
	if err != nil {
		return err
	}
	// “记住账号密码”：预填登录表单。凭据文件坏了不挡启动，跳过即可。
	if creds, ok, err := cs.LoadLogin(); err == nil && ok {
		a.userName.Set(creds.UserName)
		a.password.Set(creds.Password)
		a.remember.Set(true)
	}
	if cfg == nil {
		return nil // 首次使用：配置页
	}
	a.cfgHost.Set(cfg.Host)
	a.cfgDatabase.Set(cfg.Database)
	a.cfgUser.Set(cfg.User)
	a.cfgPassword.Set(cfg.Password)
	a.hasConfig.Set(true)
	a.page.Set(pageLogin)
	return nil
}

func (a *app) getStore() store {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.st
}

func (a *app) setStore(st store) {
	a.mu.Lock()
	old := a.st
	a.st = st
	a.mu.Unlock()
	if old != nil && old != st {
		old.Close()
	}
}

// configFromFields 收集设置表单的当前值。
func (a *app) configFromFields() Config {
	return Config{
		Host:     strings.TrimSpace(a.cfgHost.Peek()),
		Database: strings.TrimSpace(a.cfgDatabase.Peek()),
		User:     strings.TrimSpace(a.cfgUser.Peek()),
		Password: a.cfgPassword.Peek(),
	}
}

// doLogin 在后台校验账号密码，成功后进入项目页。
func (a *app) doLogin() {
	if a.loggingIn.Peek() {
		return
	}
	name := strings.TrimSpace(a.userName.Peek())
	pass := a.password.Peek()
	if name == "" || pass == "" {
		a.loginErr.Set("请输入账号和密码")
		return
	}
	cfg := a.configFromFields()
	remember := a.remember.Peek()
	c := ui.Current()
	a.loginErr.Set("")
	a.loggingIn.Set(true)
	go func() {
		var (
			st  store
			u   *User
			err error
		)
		st, err = a.openStore(cfg)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			u, err = st.Login(ctx, name, pass)
			cancel()
		}
		// 登录成功后按勾选状态保存或清除“记住的账号密码”（文件 I/O 在后台线程）。
		if err == nil && a.cfgStore != nil {
			if remember {
				_ = a.cfgStore.SaveLogin(Credentials{UserName: name, Password: pass})
			} else {
				_ = a.cfgStore.ClearLogin()
			}
		}
		c.Post(func() {
			a.loggingIn.Set(false)
			if err != nil {
				if st != nil {
					st.Close()
				}
				a.loginErr.Set(err.Error())
				return
			}
			a.setStore(st)
			a.user.Set(u)
			a.query.Set("")
			a.letter.Set("")
			a.page.Set(pageProjects)
		})
	}()
}

// testConnection 只测试连接，不保存配置。
func (a *app) testConnection() {
	cfg := a.configFromFields()
	if msg := validateConfig(cfg); msg != "" {
		a.cfgErr.Set(msg)
		a.cfgOk.Set("")
		return
	}
	c := ui.Current()
	a.cfgErr.Set("")
	a.cfgOk.Set("")
	a.cfgBusy.Set(true)
	go func() {
		st, err := a.openStore(cfg)
		if err == nil {
			st.Close()
		}
		c.Post(func() {
			a.cfgBusy.Set(false)
			if err != nil {
				a.cfgErr.Set(err.Error())
				return
			}
			a.cfgOk.Set("连接成功")
		})
	}()
}

// saveConfig 测试连接、加密保存配置，然后回到进入设置前的页面。
func (a *app) saveConfig() {
	cfg := a.configFromFields()
	if msg := validateConfig(cfg); msg != "" {
		a.cfgErr.Set(msg)
		a.cfgOk.Set("")
		return
	}
	c := ui.Current()
	a.cfgErr.Set("")
	a.cfgOk.Set("")
	a.cfgBusy.Set(true)
	go func() {
		st, err := a.openStore(cfg)
		if err != nil {
			c.Post(func() {
				a.cfgBusy.Set(false)
				a.cfgErr.Set(err.Error())
			})
			return
		}
		var saveErr error
		if a.cfgStore != nil {
			saveErr = a.cfgStore.Save(cfg)
		}
		c.Post(func() {
			a.cfgBusy.Set(false)
			if saveErr != nil {
				st.Close()
				a.cfgErr.Set("保存配置失败: " + saveErr.Error())
				return
			}
			a.hasConfig.Set(true)
			if a.user.Peek() != nil {
				// 已登录时换用新配置的连接。
				a.setStore(st)
			} else {
				st.Close()
			}
			a.page.Set(a.settingsReturn.Peek())
		})
	}()
}

// logout 断开连接并回到登录页。
func (a *app) logout() {
	a.setStore(nil)
	a.user.Set(nil)
	a.password.Set("")
	a.loginErr.Set("")
	a.query.Set("")
	a.letter.Set("")
	a.page.Set(pageLogin)
}

// gotoSettings 打开设置页，并记住返回目标。
func (a *app) gotoSettings(returnTo Page) {
	a.settingsReturn.Set(returnTo)
	a.cfgErr.Set("")
	a.cfgOk.Set("")
	a.page.Set(pageSettings)
}

func validateConfig(cfg Config) string {
	switch {
	case cfg.Host == "":
		return "请填写数据库地址"
	case cfg.Database == "":
		return "请填写数据库名"
	case cfg.User == "":
		return "请填写账号"
	}
	return ""
}

// view 是窗口的视图：按页面信号展示设置、登录或项目列表。
func (a *app) view() {
	applyTheme()
	// 最底层是全局背景图形，页面内容照常叠在上面。
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).
		Draw(drawBackground).
		Children(func() {
			ui.DynamicOn(a.page.Get, func(p Page) {
				switch p {
				case pageSettings:
					a.settingsView()
				case pageLogin:
					a.loginView()
				case pageProjects:
					a.projectsView()
				}
			})
		})
}

// field 是带标签的表单字段，input 在标签下方创建输入控件。
func field(label string, input func()) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text(label).Style(formLabel)
		input()
	})
}

// busyRow 是“处理中”的提示行。
func busyRow(text string) {
	ui.Row().Style(spinnerRow).Children(func() {
		ui.Spinner()
		ui.Text(text).Style(hint)
	})
}

func main() {
	a := newApp()
	if err := a.loadStartup(); err != nil {
		// 配置读取失败：停在设置页并展示原因，重新配置即可覆盖。
		log.Println(err)
		a.cfgErr.Set(err.Error())
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "DIDE-GO",
			Width:     1120,
			Height:    760,
			MinWidth:  860,
			MinHeight: 560,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
