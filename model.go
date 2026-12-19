package main

import (
	"sort"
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

// initialsOf 返回列表中所有项目的首字母索引，去重后排序：
// A-Z 在前，数字随后，"#" 最后。
func initialsOf(projects []Project) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range projects {
		l := Initial(p.Name)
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
