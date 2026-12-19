package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// store 是应用的数据访问层，全程只读。
type store interface {
	// Login 校验账号密码，密码按 MD5→SHA256 后与 t_User.password 比对。
	Login(ctx context.Context, userName, password string) (*User, error)
	// Projects 按 ID 倒序返回全部项目。
	Projects(ctx context.Context) ([]Project, error)
	Close() error
}

// ErrNoUser 表示账号不存在、密码错误或账号已被逻辑删除。
var ErrNoUser = errors.New("账号或密码错误")

type mysqlStore struct{ db *sql.DB }

// openStore 按配置打开连接、测试连通性，返回只读的 store。
func openStore(cfg Config) (store, error) {
	if cfg.Host == "" || cfg.Database == "" || cfg.User == "" {
		return nil, errors.New("数据库配置不完整，请先填写地址、数据库名和账号")
	}
	mc := mysql.NewConfig()
	mc.User = cfg.User
	mc.Passwd = cfg.Password
	mc.Net = "tcp"
	mc.Addr = normalizeAddr(cfg.Host)
	mc.DBName = cfg.Database
	mc.Timeout = 5 * time.Second
	mc.ReadTimeout = 15 * time.Second
	mc.WriteTimeout = 15 * time.Second
	mc.Loc = time.Local
	// 连接字符集必须走驱动的 Charset 选项（建立连接时执行 SET NAMES utf8mb4）；
	// 放进 Params 会被拼成 SET charset = …，MySQL 没有该系统变量，报错 1193。
	if err := mc.Apply(mysql.Charset("utf8mb4", "")); err != nil {
		return nil, fmt.Errorf("数据库配置有误: %w", err)
	}

	connector, err := mysql.NewConnector(mc)
	if err != nil {
		return nil, fmt.Errorf("数据库配置有误: %w", err)
	}
	// 每个连接建立后都切到只读事务，保证应用不会写库。
	db := sql.OpenDB(readOnlyConnector{connector})
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return &mysqlStore{db: db}, nil
}

// Login 执行登录校验 SQL。
func (s *mysqlStore) Login(ctx context.Context, userName, password string) (*User, error) {
	var u User
	err := s.db.QueryRowContext(ctx,
		`select id, name, userName
from t_User where userName = ? and password = ? and isDeleted = 'no' limit 1;`,
		userName, HashPassword(password),
	).Scan(&u.ID, &u.Name, &u.UserName)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNoUser
	case err != nil:
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	return &u, nil
}

// Projects 按 ID 倒序查询全部项目。
func (s *mysqlStore) Projects(ctx context.Context) ([]Project, error) {
	rows, err := s.db.QueryContext(ctx,
		`select id, name, code, createTime, lastTime from t_Project where isDeleted = 'no' order by id desc;`)
	if err != nil {
		return nil, fmt.Errorf("查询项目失败: %w", err)
	}
	defer rows.Close()

	out := []Project{}
	for rows.Next() {
		var (
			p          Project
			code       sql.NullString
			createTime sql.NullInt64
			lastTime   sql.NullInt64
		)
		if err := rows.Scan(&p.ID, &p.Name, &code, &createTime, &lastTime); err != nil {
			return nil, fmt.Errorf("读取项目失败: %w", err)
		}
		p.Code = code.String
		p.CreateTime = createTime.Int64
		p.LastTime = lastTime.Int64
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取项目失败: %w", err)
	}
	return out, nil
}

func (s *mysqlStore) Close() error { return s.db.Close() }

// readOnlyConnector 在每个连接建立后把它设为只读（尽力而为，
// 设置失败不影响连接使用）。
type readOnlyConnector struct{ driver driver.Connector }

func (c readOnlyConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.driver.Connect(ctx)
	if err != nil {
		return nil, err
	}
	if ex, ok := conn.(driver.ExecerContext); ok {
		_, _ = ex.ExecContext(ctx, "SET SESSION tx_read_only = ON", nil)
	}
	return conn, nil
}

func (c readOnlyConnector) Driver() driver.Driver { return c.driver.Driver() }

// normalizeAddr 规范化地址：没有端口时补 3306。
func normalizeAddr(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return "127.0.0.1:3306"
	}
	if net.ParseIP(host) != nil {
		return net.JoinHostPort(host, "3306")
	}
	if strings.Contains(host, ":") {
		return host // 已带端口，或 IPv6 字面量
	}
	return net.JoinHostPort(host, "3306")
}
