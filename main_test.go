package main

import (
	"context"
	"encoding/json"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fakeStore 是测试用的只读 store。
type fakeStore struct {
	user     *User
	projects []Project
	models   []Model
	groups   []ModelGroup
	enums    []Enum
	attrs    []ModelAttr
	refs     []ModelRef
	// modelsProjectID 记录最后一次 Models 查询传入的项目 ID，便于断言。
	modelsProjectID int64
	// enumsProjectID 记录最后一次 Enums 查询传入的项目 ID。
	enumsProjectID int64
	// enumAttrs 是 Enums 之外枚举属性窗口的数据；enumAttrsID 记录最后一次查询的枚举 ID。
	enumAttrs   []EnumAttr
	enumAttrsID int64
	// enumRefs 是关联枚举名称解析的数据；enumRefIDs 记录最后一次 EnumRefs 查询的枚举 ID。
	enumRefs   []Enum
	enumRefIDs []int64
	// groupIDs 记录最后一次 ModelGroups 查询传入的分组 ID。
	groupIDs []int64
	// attrsModelID 记录最后一次 ModelAttrs 查询传入的模型 ID。
	attrsModelID int64
	// refIDs 记录最后一次 ModelRefs 查询传入的模型 ID。
	refIDs []int64
}

func (f *fakeStore) Login(ctx context.Context, userName, password string) (*User, error) {
	if f.user == nil {
		return nil, ErrNoUser
	}
	return f.user, nil
}

func (f *fakeStore) Projects(ctx context.Context) ([]Project, error) {
	return f.projects, nil
}

func (f *fakeStore) Models(_ context.Context, projectID int64) ([]Model, error) {
	f.modelsProjectID = projectID
	return f.models, nil
}

func (f *fakeStore) ModelGroups(_ context.Context, ids []int64) ([]ModelGroup, error) {
	f.groupIDs = ids
	return f.groups, nil
}

func (f *fakeStore) Enums(_ context.Context, projectID int64) ([]Enum, error) {
	f.enumsProjectID = projectID
	return f.enums, nil
}

func (f *fakeStore) EnumAttrs(_ context.Context, enumID int64) ([]EnumAttr, error) {
	f.enumAttrsID = enumID
	return f.enumAttrs, nil
}

func (f *fakeStore) EnumRefs(_ context.Context, ids []int64) ([]Enum, error) {
	f.enumRefIDs = ids
	return f.enumRefs, nil
}

func (f *fakeStore) ModelAttrs(_ context.Context, modelID int64) ([]ModelAttr, error) {
	f.attrsModelID = modelID
	return f.attrs, nil
}

func (f *fakeStore) ModelRefs(_ context.Context, ids []int64) ([]ModelRef, error) {
	f.refIDs = ids
	return f.refs, nil
}

func (f *fakeStore) Close() error { return nil }

// runFrames 运行帧与投递的任务，直到 pred 为真或超时。
func runFrames(t *testing.T, tt *ui.Tester, pred func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if pred() {
			return true
		}
		if tt.FrameRequested() {
			tt.Frame()
		} else {
			runtime.Gosched()
		}
	}
	return pred()
}

// readFile 读取文件内容。
func readFile(path string) ([]byte, error) { return os.ReadFile(path) }

// tamper 翻转密文中段的一个 base64 字符，模拟配置被篡改。
func tamper(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var file struct {
		V    int    `json:"v"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return err
	}
	i := len(file.Data) / 2
	if file.Data[i] == 'A' {
		file.Data = file.Data[:i] + "B" + file.Data[i+1:]
	} else {
		file.Data = file.Data[:i] + "A" + file.Data[i+1:]
	}
	out, err := json.Marshal(file)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o600)
}

func TestHashPassword(t *testing.T) {
	// 存储格式：MD5 的十六进制字符串再做 SHA256，结果为十六进制小写。
	if got, want := HashPassword("123456"), "cdf4a007e2b02a0c49fc9b7ccfbb8a10c644f635e1765dcf2a7ab794ddc7edac"; got != want {
		t.Errorf("HashPassword(123456) = %s, want %s", got, want)
	}
	if got, want := HashPassword("admin"), "465c194afb65670f38322df087f0a9bb225cc257e43eb4ac5a0c98ef5b3173ac"; got != want {
		t.Errorf("HashPassword(admin) = %s, want %s", got, want)
	}
}

func TestInitial(t *testing.T) {
	cases := map[string]string{
		"北京项目":  "B", // 中文取拼音首字母
		"上海总部":  "S",
		"alpha": "A", // ASCII 字母大写
		"3号仓库":  "3", // 数字原样
		"（测试）":  "C", // 标点跳过后取第一个可索引字符
		"。":     "#", // 全是标点
		"":      "#",
	}
	for name, want := range cases {
		if got := Initial(name); got != want {
			t.Errorf("Initial(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestFilterAndInitials(t *testing.T) {
	projects := []Project{
		{ID: 3, Name: "北京项目", Code: "BJ-001"},
		{ID: 2, Name: "上海项目", Code: "SH-002"},
		{ID: 1, Name: "Alpha", Code: "AL-003"},
	}
	if got := filterProjects(projects, "bj"); len(got) != 1 || got[0].ID != 3 {
		t.Errorf("filterProjects(bj) = %+v", got)
	}
	if got := filterProjects(projects, "项目"); len(got) != 2 {
		t.Errorf("filterProjects(项目) = %+v", got)
	}
	if got := filterProjects(projects, ""); len(got) != 3 {
		t.Errorf("filterProjects(空) = %+v", got)
	}
	want := []string{"A", "B", "S"}
	if got := initialsOf(projects); !slices.Equal(got, want) {
		t.Errorf("initialsOf = %v, want %v", got, want)
	}
}

func TestConfigStoreRoundTrip(t *testing.T) {
	cs := &ConfigStore{dir: t.TempDir()}

	// 没有配置文件时返回 (nil, nil)。
	if cfg, err := cs.Load(); err != nil || cfg != nil {
		t.Fatalf("Load on empty dir = %v, %v", cfg, err)
	}

	want := Config{Host: "192.168.1.10:3306", Database: "dide", User: "root", Password: "s3cret"}
	if err := cs.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := cs.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || *got != want {
		t.Fatalf("Load = %+v, want %+v", got, want)
	}

	// 配置文件里不能出现明文密码。
	raw, err := readFile(cs.configPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "s3cret") || strings.Contains(string(raw), "192.168.1.10") {
		t.Errorf("配置文件包含明文: %s", raw)
	}

	// 密文被篡改时报错而不是返回半份数据。
	if err := tamper(cs.configPath()); err != nil {
		t.Fatal(err)
	}
	if _, err := cs.Load(); err == nil {
		t.Error("篡改后的配置应当加载失败")
	}
}

func TestSettingsView(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 640, 520)

	if err := tt.Click("数据库地址"); err != nil {
		t.Fatal(err)
	}
	tt.Type("192.168.1.10:3306")
	if got := a.cfgHost.Peek(); got != "192.168.1.10:3306" {
		t.Errorf("cfgHost = %q", got)
	}
	if err := tt.Click("数据库名"); err != nil {
		t.Fatal(err)
	}
	tt.Type("dide")
	if got := a.cfgDatabase.Peek(); got != "dide" {
		t.Errorf("cfgDatabase = %q", got)
	}
	if err := tt.Click("账号"); err != nil {
		t.Fatal(err)
	}
	tt.Type("root")
	if got := a.cfgUser.Peek(); got != "root" {
		t.Errorf("cfgUser = %q", got)
	}
	if !tt.HasText("数据库配置") {
		t.Errorf("texts %q", tt.Texts())
	}
	// 首次配置没有返回按钮。
	if slices.Contains(tt.Texts(), "返回") {
		t.Errorf("首次配置不应有返回按钮: %v", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

func TestLoginFlow(t *testing.T) {
	a := newApp()
	a.page.Set(pageLogin)
	a.openStore = func(Config) (store, error) {
		return &fakeStore{user: &User{ID: 7, Name: "张三", UserName: "zhangsan"}}, nil
	}
	a.userName.Set("zhangsan")
	a.password.Set("secret")

	tt := ui.NewTester(a.view, 640, 520)
	if err := tt.Click("登录"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return a.page.Peek() == pageProjects }) {
		t.Fatalf("登录后应进入项目页, page=%v loginErr=%q", a.page.Peek(), a.loginErr.Peek())
	}
	tt.Frame()
	if u := a.user.Peek(); u == nil || u.Name != "张三" {
		t.Errorf("user = %+v", u)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

func TestRememberLogin(t *testing.T) {
	dir := t.TempDir()
	cs := &ConfigStore{dir: dir}

	// 勾选“记住账号密码”登录成功 → 凭据加密保存。
	a := newApp()
	a.cfgStore = cs
	a.page.Set(pageLogin)
	a.openStore = func(Config) (store, error) {
		return &fakeStore{user: &User{ID: 1, Name: "张三", UserName: "zhangsan"}}, nil
	}
	a.userName.Set("zhangsan")
	a.password.Set("secret")
	a.remember.Set(true)

	tt := ui.NewTester(a.view, 640, 520)
	if !tt.HasText("记住账号密码") {
		t.Errorf("登录页应有记住账号密码选项: %v", tt.Texts())
	}
	if err := tt.Click("登录"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return a.page.Peek() == pageProjects }) {
		t.Fatalf("登录失败: page=%v err=%q", a.page.Peek(), a.loginErr.Peek())
	}
	creds, ok, err := cs.LoadLogin()
	if err != nil || !ok {
		t.Fatalf("LoadLogin = %v, %v", ok, err)
	}
	if creds.UserName != "zhangsan" || creds.Password != "secret" {
		t.Errorf("保存的凭据 = %+v", creds)
	}
	raw, err := readFile(cs.loginPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "secret") {
		t.Errorf("凭据文件包含明文密码: %s", raw)
	}

	// 下次启动：预填账号密码、勾选记住，并进入登录页。
	if err := cs.Save(Config{Host: "127.0.0.1:3306", Database: "dide", User: "root"}); err != nil {
		t.Fatal(err)
	}
	b := newApp()
	b.cfgStore = &ConfigStore{dir: dir}
	if err := b.loadStartup(); err != nil {
		t.Fatal(err)
	}
	if b.userName.Peek() != "zhangsan" || b.password.Peek() != "secret" || !b.remember.Peek() {
		t.Errorf("预填失败: user=%q pass=%q remember=%v", b.userName.Peek(), b.password.Peek(), b.remember.Peek())
	}
	if b.page.Peek() != pageLogin || !b.hasConfig.Peek() {
		t.Errorf("page=%v hasConfig=%v", b.page.Peek(), b.hasConfig.Peek())
	}

	// 取消勾选后登录成功 → 清除已保存的凭据。
	c := newApp()
	c.cfgStore = &ConfigStore{dir: dir}
	c.page.Set(pageLogin)
	c.openStore = a.openStore
	c.userName.Set("zhangsan")
	c.password.Set("secret")
	c.remember.Set(false)

	tt2 := ui.NewTester(c.view, 640, 520)
	if err := tt2.Click("登录"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt2, func() bool { return c.page.Peek() == pageProjects }) {
		t.Fatalf("登录失败: page=%v err=%q", c.page.Peek(), c.loginErr.Peek())
	}
	if _, ok, err := cs.LoadLogin(); err != nil || ok {
		t.Errorf("取消勾选后应清除凭据: ok=%v err=%v", ok, err)
	}
}

func TestLoginRejectsBadPassword(t *testing.T) {
	a := newApp()
	a.page.Set(pageLogin)
	a.openStore = func(Config) (store, error) { return &fakeStore{}, nil } // user 为 nil → ErrNoUser
	a.userName.Set("nobody")
	a.password.Set("wrong")

	tt := ui.NewTester(a.view, 640, 520)
	if err := tt.Click("登录"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return a.loginErr.Peek() != "" }) {
		t.Fatal("登录失败应展示错误")
	}
	tt.Frame()
	if a.page.Peek() != pageLogin {
		t.Errorf("登录失败不应离开登录页, page=%v", a.page.Peek())
	}
	if !tt.HasText("账号或密码错误") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestProjectsView(t *testing.T) {
	a := newApp()
	a.page.Set(pageProjects)
	a.user.Set(&User{ID: 1, Name: "张三", UserName: "zhangsan"})
	a.setStore(&fakeStore{projects: []Project{
		{ID: 3, Name: "北京项目", Code: "BJ-001", CreateTime: 1700000000000, LastTime: 1700000001000},
		{ID: 2, Name: "上海项目", Code: "SH-002"},
		{ID: 1, Name: "Alpha", Code: "AL-003"},
	}})

	tt := ui.NewTester(a.view, 1000, 720)
	if !runFrames(t, tt, func() bool { return tt.HasText("北京项目") }) {
		t.Fatalf("项目未加载: %v", tt.Texts())
	}
	tt.Frame()

	texts := tt.Texts()
	join := strings.Join(texts, "|")
	for _, want := range []string{"北京项目", "上海项目", "Alpha", "BJ-001", "创建 " + formatTime(1700000000000)} {
		if !strings.Contains(join, want) {
			t.Errorf("缺少 %q: %v", want, texts)
		}
	}
	// 按 ID 倒序：北京(3) 在 上海(2) 之前，上海在 Alpha(1) 之前。
	if i, j, k := slices.Index(texts, "北京项目"), slices.Index(texts, "上海项目"), slices.Index(texts, "Alpha"); !(i >= 0 && i < j && j < k) {
		t.Errorf("卡片顺序应为 ID 倒序: %v", texts)
	}
	// 索引条包含各首字母。
	for _, letter := range []string{"A", "B", "S"} {
		if !slices.Contains(texts, letter) {
			t.Errorf("索引条缺少 %q: %v", letter, texts)
		}
	}
	// 卡片必须有正常宽度（回归：宫格宽度塌陷成一条竖线）。
	if rect, ok := tt.Find("北京项目"); !ok {
		t.Error("找不到北京项目卡片")
	} else if rect.W < 250 {
		t.Errorf("卡片宽度异常塌陷: %.0f DIP", rect.W)
	}
	// 当前用户显示在顶部。
	if !tt.HasText("张三") {
		t.Errorf("缺少当前用户: %v", texts)
	}

	// 索引导航：点字母只展示对应首字母的项目，不滚动。
	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return !tt.HasText("上海项目") }) {
		t.Fatalf("点 B 后应只留 B 开头的项目: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("北京项目") {
		t.Errorf("点 B 后应保留北京项目: %v", tt.Texts())
	}
	if tt.HasText("Alpha") {
		t.Errorf("点 B 后不应出现 Alpha: %v", tt.Texts())
	}
	// 再点一次取消筛选。
	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return tt.HasText("Alpha") && tt.HasText("北京项目") }) {
		t.Fatalf("再点 B 应恢复全部项目: %v", tt.Texts())
	}
	// 点别的字母切换，点“全部”恢复。
	if err := tt.Click("S"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return !tt.HasText("北京项目") }) {
		t.Fatalf("点 S 后应只留 S 开头的项目: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("上海项目") {
		t.Errorf("点 S 后应保留上海项目: %v", tt.Texts())
	}
	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}
	if !runFrames(t, tt, func() bool { return tt.HasText("北京项目") && tt.HasText("Alpha") }) {
		t.Fatalf("点全部后应恢复全部项目: %v", tt.Texts())
	}
	tt.Frame()
	if a.letter.Peek() != "" {
		t.Errorf("点全部后 letter 应清空, got %q", a.letter.Peek())
	}

	// 搜索过滤。
	if err := tt.Click("搜索项目"); err != nil {
		t.Fatal(err)
	}
	tt.Type("上海")
	if !runFrames(t, tt, func() bool { return !tt.HasText("北京项目") }) {
		t.Fatalf("搜索后应过滤掉北京项目: %v", tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("上海项目") {
		t.Errorf("搜索后应保留上海项目: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}
