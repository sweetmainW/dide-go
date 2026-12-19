package main

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

// Page 是窗口当前展示的页面。
type Page int

const (
	pageSettings Page = iota
	pageLogin
	pageProjects
)

// Config 是数据库连接配置，保存时整体加密写入本地文件。
type Config struct {
	Host     string `json:"host"`     // 数据库地址，host[:port]
	Database string `json:"database"` // 数据库名
	User     string `json:"user"`     // 账号
	Password string `json:"password"` // 密码
}

// User 是 t_User 表中通过校验的登录用户。
type User struct {
	ID       int64
	Name     string
	UserName string
}

// Project 是 t_Project 表的一行，时间字段为毫秒级时间戳。
type Project struct {
	ID         int64
	Name       string
	Code       string
	CreateTime int64
	LastTime   int64
}

// Model 是 t_DwModel 表的一行（项目下的数据模型），时间字段为毫秒级时间戳。
type Model struct {
	ID           int64
	Name         string
	Code         string
	DwModelGroup string // 模型分组 ID（十进制字符串），对应 ModelGroup.ID
	CreateTime   int64
	LastTime     int64
}

// ModelGroup 是 t_DwModelGroup 表的一行：模型分组，供模型页的分组筛选使用。
type ModelGroup struct {
	ID   int64
	Name string
}

// Enum 是 t_DwEnum 表的一行（项目下的枚举），时间字段为毫秒级时间戳。
type Enum struct {
	ID         int64
	Name       string
	Code       string
	CreateTime int64
	LastTime   int64
}

// ModelAttr 是 t_DwModelAttr 表的一行（模型的字段属性），时间字段为毫秒级时间戳。
// maxLength、defaultValue 等列在库中可能是字符型也可能是数值型，统一按字符串接收。
type ModelAttr struct {
	ID           int64
	Name         string
	Code         string
	MaxLength    string
	DefaultValue string
	JoinType     string // 关联类型：joinNone / joinEnum / joinModel
	DwEnum       string // 关联的枚举 ID（十进制字符串）
	DwModelJoin  string // 关联的模型 ID（十进制字符串）
	DwJavaType   string // 字段类型：dwJavaString / dwJavaInt / dwJavaDouble / dwJavaLong / dwJavaManyToManyStr
	CreateTime   int64
	LastTime     int64
}

// EnumAttr 是 t_DwEnumAttr 表的一行（枚举的取值），时间字段为毫秒级时间戳。
// sortNo、colorValue 在库中可能是字符型也可能是数值型，统一按字符串接收。
type EnumAttr struct {
	ID         int64
	Name       string
	Code       string
	SortNo     string
	ColorValue string // CSS 颜色写法，如 yellow、#ffcc00
	CreateTime int64
	LastTime   int64
}

// ModelRef 是 t_DwModel 的 id、name、code，用于把属性上的关联模型 ID 解析成名称。
type ModelRef struct {
	ID   int64
	Name string
	Code string
}

// attrModelJoinIDs 收集属性中关联模型（joinModel）的模型 ID，去重后供批量查询名称。
func attrModelJoinIDs(attrs []ModelAttr) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(attrs))
	for _, a := range attrs {
		if a.JoinType != "joinModel" {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimSpace(a.DwModelJoin), 10, 64)
		if err != nil || id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// attrEnumIDs 收集属性中关联枚举（joinEnum）的枚举 ID，去重后供批量查询名称。
func attrEnumIDs(attrs []ModelAttr) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(attrs))
	for _, a := range attrs {
		if a.JoinType != "joinEnum" {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimSpace(a.DwEnum), 10, 64)
		if err != nil || id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// modelGroupIDs 从已加载的模型数据里收集去重后的分组 ID（dwModelGroup 存十进制字符串），
// 供随后按 ID 查询分组名称，避免在 SQL 里对模型表做子查询。
func modelGroupIDs(models []Model) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(models))
	for _, m := range models {
		id, err := strconv.ParseInt(strings.TrimSpace(m.DwModelGroup), 10, 64)
		if err != nil || id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// formatTime 把毫秒级时间戳格式化为本地时间；0 或负数显示为 "-"。
func formatTime(ms int64) string {
	if ms <= 0 {
		return "-"
	}
	return time.UnixMilli(ms).Format("2006-01-02 15:04:05")
}

// filterProjects 按关键字过滤项目：名称或编码包含关键字（不区分大小写）。
func filterProjects(projects []Project, keyword string) []Project {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return projects
	}
	out := make([]Project, 0, len(projects))
	for _, p := range projects {
		if strings.Contains(strings.ToLower(p.Name), keyword) ||
			strings.Contains(strings.ToLower(p.Code), keyword) {
			out = append(out, p)
		}
	}
	return out
}

// filterModels 按关键字过滤模型：名称或编码包含关键字（不区分大小写）。
func filterModels(models []Model, keyword string) []Model {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return models
	}
	out := make([]Model, 0, len(models))
	for _, m := range models {
		if strings.Contains(strings.ToLower(m.Name), keyword) ||
			strings.Contains(strings.ToLower(m.Code), keyword) {
			out = append(out, m)
		}
	}
	return out
}

// filterEnums 按关键字过滤枚举：名称或代码包含关键字（不区分大小写）。
func filterEnums(enums []Enum, keyword string) []Enum {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return enums
	}
	out := make([]Enum, 0, len(enums))
	for _, e := range enums {
		if strings.Contains(strings.ToLower(e.Name), keyword) ||
			strings.Contains(strings.ToLower(e.Code), keyword) {
			out = append(out, e)
		}
	}
	return out
}

// enumInitials 返回枚举列表的名称首字母索引（Name 为中文时取拼音首字母），规则同 initialsOf。
func enumInitials(enums []Enum) []string {
	return fieldInitials(enums, func(e Enum) string { return e.Name })
}

// enumCodeInitials 返回枚举列表的代码首字母索引，规则同 modelCodeInitials。
func enumCodeInitials(enums []Enum) []string {
	return fieldInitials(enums, func(e Enum) string { return e.Code })
}

// filterEnumAttrs 按关键字过滤枚举属性：名称或代码包含关键字（不区分大小写）。
func filterEnumAttrs(attrs []EnumAttr, keyword string) []EnumAttr {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return attrs
	}
	out := make([]EnumAttr, 0, len(attrs))
	for _, a := range attrs {
		if strings.Contains(strings.ToLower(a.Name), keyword) ||
			strings.Contains(strings.ToLower(a.Code), keyword) {
			out = append(out, a)
		}
	}
	return out
}

// initialsOf 返回列表中所有项目的首字母索引，去重后排序：
// A-Z 在前，数字随后，"#" 最后。
func initialsOf(projects []Project) []string {
	names := make([]string, len(projects))
	for i, p := range projects {
		names[i] = p.Name
	}
	return initialsOfNames(names)
}

// modelInitials 返回模型列表的名称首字母索引（Name 为中文时取拼音首字母），规则同 initialsOf。
func modelInitials(models []Model) []string {
	return modelFieldInitials(models, func(m Model) string { return m.Name })
}

// modelCodeInitials 返回模型列表的编码首字母索引（Code 通常为 ASCII，取首字符大写）。
func modelCodeInitials(models []Model) []string {
	return modelFieldInitials(models, func(m Model) string { return m.Code })
}

// filterAttrs 按关键字过滤模型属性：名称或代码包含关键字（不区分大小写）。
func filterAttrs(attrs []ModelAttr, keyword string) []ModelAttr {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return attrs
	}
	out := make([]ModelAttr, 0, len(attrs))
	for _, a := range attrs {
		if strings.Contains(strings.ToLower(a.Name), keyword) ||
			strings.Contains(strings.ToLower(a.Code), keyword) {
			out = append(out, a)
		}
	}
	return out
}

// attrInitials 返回模型属性列表的名称首字母索引（Name 为中文时取拼音首字母），规则同 initialsOf。
func attrInitials(attrs []ModelAttr) []string {
	return fieldInitials(attrs, func(a ModelAttr) string { return a.Name })
}

// attrCodeInitials 返回模型属性列表的代码首字母索引，规则同 modelCodeInitials。
func attrCodeInitials(attrs []ModelAttr) []string {
	return fieldInitials(attrs, func(a ModelAttr) string { return a.Code })
}

// attrJavaTypes 收集属性数据里实际出现的字段类型（去重，空类型跳过），
// 按枚举顺序排列，供属性页的类型筛选行使用。
func attrJavaTypes(attrs []ModelAttr) []string {
	seen := map[string]bool{}
	var out []string
	for _, a := range attrs {
		kind := strings.TrimSpace(a.DwJavaType)
		if kind == "" || seen[kind] {
			continue
		}
		seen[kind] = true
		out = append(out, kind)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return javaTypeOrder(out[i]) < javaTypeOrder(out[j])
	})
	return out
}

// javaTypeOrder 给字段类型一个固定的展示顺序：按枚举列出的先后，未知类型排在最后。
func javaTypeOrder(v string) int {
	switch v {
	case "dwJavaString":
		return 0
	case "dwJavaInt":
		return 1
	case "dwJavaDouble":
		return 2
	case "dwJavaLong":
		return 3
	case "dwJavaManyToManyStr":
		return 4
	}
	return 5
}

// attrTypeOptions 返回类型筛选行的全部选项：实际出现的字段类型，
// 后接实际出现的关联枚举（joinEnum）与关联模型（joinModel）。
func attrTypeOptions(attrs []ModelAttr) []string {
	out := attrJavaTypes(attrs)
	var hasEnum, hasModel bool
	for _, a := range attrs {
		switch strings.TrimSpace(a.JoinType) {
		case "joinEnum":
			hasEnum = true
		case "joinModel":
			hasModel = true
		}
	}
	if hasEnum {
		out = append(out, "joinEnum")
	}
	if hasModel {
		out = append(out, "joinModel")
	}
	return out
}

// attrTypeOptionLabel 返回类型筛选项的显示名称：关联筛选项用 joinTypeLabel，其余按字段类型翻译。
func attrTypeOptionLabel(id string) string {
	switch id {
	case "joinEnum", "joinModel":
		return joinTypeLabel(id)
	}
	return javaTypeLabel(id)
}

// attrMatchesType 判断属性是否命中类型筛选：关联筛选项按 joinType 匹配，其余按 dwJavaType 匹配。
func attrMatchesType(a ModelAttr, id string) bool {
	switch id {
	case "joinEnum", "joinModel":
		return a.JoinType == id
	}
	return a.DwJavaType == id
}

// javaTypeLabel 把 dwJavaType 的枚举值翻译成中文；空值显示为 "-"，未知值原样展示。
func javaTypeLabel(v string) string {
	switch v {
	case "dwJavaString":
		return "字符串"
	case "dwJavaInt":
		return "整型"
	case "dwJavaDouble":
		return "浮点数"
	case "dwJavaLong":
		return "长整型"
	case "dwJavaManyToManyStr":
		return "字符串风格中间表"
	case "":
		return "-"
	}
	return v
}

// joinTypeLabel 把 joinType 的枚举值翻译成中文；空值显示为 "-"，未知值原样展示。
func joinTypeLabel(v string) string {
	switch v {
	case "joinNone":
		return "不关联"
	case "joinEnum":
		return "关联枚举"
	case "joinModel":
		return "关联模型"
	case "":
		return "-"
	}
	return v
}

// attrJoinText 渲染属性的关联描述：不关联、关联枚举 + 枚举名称、关联模型 + 模型名称。
// 名称解析不到（目标不存在或没有名称）时回落到对应的 ID。
func attrJoinText(a ModelAttr, enumName, modelName string) string {
	switch a.JoinType {
	case "joinEnum":
		if name := strings.TrimSpace(enumName); name != "" {
			return "关联枚举 " + name
		}
		return "关联枚举 " + attrRef(a.DwEnum)
	case "joinModel":
		if name := strings.TrimSpace(modelName); name != "" {
			return "关联模型 " + name
		}
		return "关联模型 " + attrRef(a.DwModelJoin)
	}
	return joinTypeLabel(a.JoinType)
}

// attrRef 把关联目标 ID 显示出来；没有 ID 时显示 "-"。
func attrRef(id string) string {
	if strings.TrimSpace(id) == "" {
		return "-"
	}
	return id
}

// attrValue 显示属性的可选文本字段；空值显示为 "-"。
func attrValue(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}
	return v
}

// modelFieldInitials 按指定字段提取首字母索引，名称与编码两排索引共用同一套去重/排序规则。
func modelFieldInitials(models []Model, value func(Model) string) []string {
	return fieldInitials(models, value)
}

// fieldInitials 是模型、属性列表的首字母索引共用实现：逐个取字段值求首字母，去重后排序。
func fieldInitials[T any](items []T, value func(T) string) []string {
	values := make([]string, len(items))
	for i, item := range items {
		values[i] = value(item)
	}
	return initialsOfNames(values)
}

// initialsOfNames 是首字母索引的共用实现：去重后按 A-Z、数字、"#" 排序。
func initialsOfNames(names []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, name := range names {
		l := Initial(name)
		if !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return initialOrder(out[i]) < initialOrder(out[j])
	})
	return out
}

// initialOrder 给索引字母一个排序序号：A-Z 为 0-25，数字 100 起，# 最后。
func initialOrder(letter string) int {
	if letter == "#" || letter == "" {
		return 1000
	}
	r := rune(letter[0])
	switch {
	case r >= 'A' && r <= 'Z':
		return int(r - 'A')
	case r >= '0' && r <= '9':
		return 100 + int(r-'0')
	}
	return 500
}
