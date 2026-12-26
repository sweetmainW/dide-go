# DIDE-GO

基于 [MyGo](https://mygo.run/zh)（原生 UI）和 Go 开发的桌面应用：配置 MySQL 数据库连接、登录后以卡片宫格浏览全部项目。应用全程只读访问数据库。

> 阶段进度、已完成功能清单与后续模块规划见 [docs/PROGRESS.md](docs/PROGRESS.md)。

## 功能

1. **数据库配置（首次使用必填，之后可修改）**
   - 配置项：数据库地址（`host[:port]`，缺省端口 3306）、数据库名、账号、密码；
   - 保存前会先测试连接，成功后加密（AES-256-GCM）写入本地配置文件；
   - 配置文件位于系统用户配置目录下的 `dide-go/`（Windows 为 `%APPDATA%\dide-go\`）：
     `config.json` 只存密文，`key.bin` 是本地密钥，两文件仅当前用户可读写；
   - 页面上提供「测试连接」按钮，配置错误会在页面上提示。

2. **登录**
   - 校验 SQL：`select id, name, userName from t_User where userName = ? and password = ? and isDeleted = 'no' limit 1;`
   - 密码存储算法：**先 MD5、再 SHA256**（MD5 取十六进制小写字符串，再对该字符串做 SHA256，结果为十六进制小写）；
   - 登录成功后进入项目页，失败展示「账号或密码错误」；
   - **记住账号密码**：勾选后登录成功会把账号密码加密保存在本地（配置目录下的 `login.json`，与配置同一密钥），下次启动自动预填并勾选，直接点「登录」即可；取消勾选后登录会清除已保存的凭据；登录失败不会改动已保存的凭据。

3. **项目列表**
   - 顶部搜索框：按项目名称或编码即时过滤（不区分大小写）；
   - 单字母索引导航条：取项目名首字的**拼音首字母**（中文取拼音，字母数字原样大写，其余归 `#`）；点击字母**只展示**该项目字母开头的项目（不滚动），选中的字母高亮，再点一次或点「全部」恢复，字母来自搜索结果，随搜索词联动；
   - 卡片宫格：展示 `name`、`code`、`createTime`、`lastTime`（毫秒时间戳格式化为本地时间），按 **ID 倒序**排列；
   - 单排最多 6 个卡片：单元格最小宽 300 DIP、间距 12 DIP，宫格最大宽 1860 DIP（`6×300+5×12`），更宽的窗口也不会超过 6 列，超出时居中显示；
   - 宫格使用虚拟化网格（`ui.GridView`），项目很多也只渲染可见行；无分页。

## 数据库表

| 表 | 字段 |
| --- | --- |
| `t_User` | `id`、`name`、`userName`、`password`、`isDeleted`（`no` 未删除 / `yes` 已删除） |
| `t_Project` | `id`、`name`、`code`、`createTime`（毫秒时间戳）、`lastTime`（毫秒时间戳） |

应用只执行 `select` 查询，并在每个连接建立后执行 `SET SESSION tx_read_only = ON`（尽力而为）以保证只读。

## 环境要求

- Go 1.27+（构建时会按 `go.mod` 自动下载对应工具链）
- 无需 Bun / Node、无需 cgo；Windows 上运行原生 UI 无额外依赖

## 主题与字体

界面参考 Claude Code 的终端风格，跟随系统切换暖白和炭灰两套配色。主按钮、筛选选中项、项目编码和聚焦环使用陶土橙。登录与配置页采用细线边框，右上角的像素日落由 MyGo 绘制。

| 外观 | 窗口 | 卡片与输入框 | 正文 | 强调色 |
| --- | --- | --- | --- | --- |
| 浅色 | `#f8f7f2` | `#fffefb` | `#302e29` | `#b64f2c` |
| 深色 | `#1f1f1d` | `#292926` | `#f3f0e8` | `#ef936c` |

所有窗口共用 `theme.go` 的字体列表，并保留系统文字缩放和高对比度设置。应用使用本机字体，无需额外下载。

- 英文和数字优先用 **JetBrains Mono**，缺少时依次尝试 Cascadia Mono、Menlo、Consolas 等等宽字体。
- 中文优先用 **Noto Sans SC**，缺少时尝试 Noto Sans CJK SC、思源黑体、苹方、微软雅黑 UI 等字体。

## 开发与构建

```bash
go tool mygo dev     # 开发模式：改 .go 文件自动重编译重启
go test ./...        # 视图测试（不打开窗口）+ 单元测试
go tool mygo vet .   # MyGo 静态检查（信号、元素创建位置等）
go tool mygo build   # 打包到 build/windows-amd64/（含安装包）
```

## 代码结构

| 文件 | 职责 |
| --- | --- |
| `main.go` | 应用状态（信号）、登录/保存配置/测试连接等动作、页面路由、窗口入口 |
| `view_settings.go` | 数据库配置页 |
| `view_login.go` | 登录页 |
| `view_projects.go` | 项目页：搜索框、A-Z 索引条、卡片宫格 |
| `horizon.go` | 登录与配置页的像素日落 |
| `theme.go` | 浅色与深色主题、中英文字体及系统偏好 |
| `internal/logo/` | D 字标志的几何、配色与矢量绘制（界面与图标共用） |
| `cmd/genicon/` | 生成 `resources/icon.png` 的工具：`go run ./cmd/genicon` |
| `config.go` | 本地配置与“记住的账号密码”的加密读写（AES-256-GCM + 本地密钥文件） |
| `db.go` | MySQL 只读访问：登录校验、项目查询 |
| `password.go` | MD5 → SHA256 密码哈希 |
| `pinyin.go` | 项目名首字拼音首字母 |
| `model.go` | 数据结构、搜索过滤、索引字母排序 |
| `styles.go` | 共享样式 |
