package main

import (
	"strings"
	"unicode"

	"github.com/mozillazg/go-pinyin"
)

// initialArgs 只要拼音首字母，如 “北” → “b”。
var initialArgs = pinyin.Args{Style: pinyin.FirstLetter}

// Initial 返回项目名首字的拼音首字母（大写），作为单字母索引：
// 中文取拼音首字母；ASCII 字母数字原样大写；其余字符跳过继续取，
// 全部跳完仍没有结果时归入 "#"。
func Initial(name string) string {
	for _, r := range name {
		if py := pinyin.SinglePinyin(r, initialArgs); len(py) > 0 && py[0] != "" {
			return strings.ToUpper(py[0][:1])
		}
		if r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return strings.ToUpper(string(r))
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			// 其他文字（假名、谚文、西里尔字母等）没有拼音首字母。
			return "#"
		}
		// 空格、标点等不作索引，继续看下一个字符。
	}
	return "#"
}
