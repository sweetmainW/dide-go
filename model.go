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

// modelFieldInitials 按指定字段提取首字母索引，名称与编码两排索引共用同一套去重/排序规则。
func modelFieldInitials(models []Model, value func(Model) string) []string {
	values := make([]string, len(models))
	for i, m := range models {
		values[i] = value(m)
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
