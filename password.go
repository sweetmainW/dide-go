package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
)

// HashPassword 按“先 MD5、再 SHA256”生成密码的存储值：
// MD5 取十六进制小写字符串，再对该字符串做 SHA256，结果同样为十六进制小写。
func HashPassword(password string) string {
	sum := md5.Sum([]byte(password))
	next := sha256.Sum256([]byte(hex.EncodeToString(sum[:])))
	return hex.EncodeToString(next[:])
}
