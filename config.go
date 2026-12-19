package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ConfigStore 把数据库配置加密后保存在本地配置目录（os.UserConfigDir()/dide-go/）：
// config.json 只存密文，密钥放在同目录的 key.bin 里，两文件都仅当前用户可读写。
type ConfigStore struct {
	dir string
}

// NewConfigStore 返回应用的配置存储。
func NewConfigStore() (*ConfigStore, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("获取配置目录失败: %w", err)
	}
	return &ConfigStore{dir: filepath.Join(base, "dide-go")}, nil
}

func (s *ConfigStore) configPath() string { return filepath.Join(s.dir, "config.json") }
func (s *ConfigStore) keyPath() string    { return filepath.Join(s.dir, "key.bin") }

// Load 读取并解密配置。还没有配置文件时返回 (nil, nil)。
func (s *ConfigStore) Load() (*Config, error) {
	var cfg Config
	ok, err := s.loadEncrypted(s.configPath(), &cfg)
	if err != nil || !ok {
		return nil, err
	}
	return &cfg, nil
}

// Save 加密保存配置，覆盖旧文件。
func (s *ConfigStore) Save(cfg Config) error {
	return s.saveEncrypted(s.configPath(), cfg)
}

// Credentials 是“记住账号密码”保存的登录凭据。
type Credentials struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
}

// SaveLogin 加密保存登录账号密码。
func (s *ConfigStore) SaveLogin(c Credentials) error {
	return s.saveEncrypted(s.loginPath(), c)
}

// LoadLogin 读取记住的登录凭据；没有记录时 ok 为 false。
func (s *ConfigStore) LoadLogin() (Credentials, bool, error) {
	var c Credentials
	ok, err := s.loadEncrypted(s.loginPath(), &c)
	if err != nil || !ok {
		return Credentials{}, false, err
	}
	return c, true, nil
}

// ClearLogin 删除记住的登录凭据（取消勾选后登录时调用）。
func (s *ConfigStore) ClearLogin() error {
	err := os.Remove(s.loginPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *ConfigStore) loginPath() string { return filepath.Join(s.dir, "login.json") }

// saveEncrypted 把 v 序列化后加密写入 path。
func (s *ConfigStore) saveEncrypted(path string, v any) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}
	key, err := s.key()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(v)
	if err != nil {
		return err
	}
	data, err := encrypt(key, plain)
	if err != nil {
		return err
	}
	out, err := json.MarshalIndent(struct {
		V    int    `json:"v"`
		Data string `json:"data"`
	}{V: 1, Data: data}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		return fmt.Errorf("写入配置失败: %w", err)
	}
	return nil
}

// loadEncrypted 读取并解密 path 到 v。文件不存在时 ok 为 false。
func (s *ConfigStore) loadEncrypted(path string, v any) (ok bool, err error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("读取配置失败: %w", err)
	}
	var file struct {
		V    int    `json:"v"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return false, errors.New("配置文件已损坏，请重新配置")
	}
	key, err := s.key()
	if err != nil {
		return false, err
	}
	plain, err := decrypt(key, file.Data)
	if err != nil {
		return false, errors.New("配置文件无法解密，请重新配置")
	}
	if err := json.Unmarshal(plain, v); err != nil {
		return false, errors.New("配置文件已损坏，请重新配置")
	}
	return true, nil
}

// key 返回 32 字节的 AES 密钥，第一次使用时生成并保存。
func (s *ConfigStore) key() ([]byte, error) {
	raw, err := os.ReadFile(s.keyPath())
	if err == nil {
		if len(raw) != 32 {
			return nil, errors.New("密钥文件已损坏，请重新配置")
		}
		return raw, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取密钥失败: %w", err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("生成密钥失败: %w", err)
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建配置目录失败: %w", err)
	}
	if err := os.WriteFile(s.keyPath(), key, 0o600); err != nil {
		return nil, fmt.Errorf("写入密钥失败: %w", err)
	}
	return key, nil
}

// encrypt 用 AES-256-GCM 加密，输出 base64(nonce||密文)。
func encrypt(key, plain []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, plain, nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

// decrypt 解开 encrypt 的输出。
func decrypt(key []byte, data string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(raw) < gcm.NonceSize() {
		return nil, errors.New("密文太短")
	}
	nonce, sealed := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	return gcm.Open(nil, nonce, sealed, nil)
}
