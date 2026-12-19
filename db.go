package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"strconv"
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
	// Models 按 ID 倒序返回指定项目下未删除的全部数据模型，不分页。
	Models(ctx context.Context, projectID int64) ([]Model, error)
	// ModelGroups 按分组 ID 返回 t_DwModelGroup 的 id、name；ID 由调用方从模型数据去重得到。
	ModelGroups(ctx context.Context, ids []int64) ([]ModelGroup, error)
	// Enums 按 ID 倒序返回指定项目下未删除的全部枚举，不分页。
	Enums(ctx context.Context, projectID int64) ([]Enum, error)
	// EnumAttrs 按 ID 倒序返回指定枚举未删除的全部取值属性，不分页。
	EnumAttrs(ctx context.Context, enumID int64) ([]EnumAttr, error)
	// ModelAttrs 按 ID 倒序返回指定模型未删除的全部字段属性，不分页。
	ModelAttrs(ctx context.Context, modelID int64) ([]ModelAttr, error)
	// ModelRefs 按 ID 返回 t_DwModel 的 id、name、code，用于把关联模型 ID 解析成名称。
	ModelRefs(ctx context.Context, ids []int64) ([]ModelRef, error)
	// EnumRefs 按 ID 返回 t_DwEnum 的 id、name、code，用于把关联枚举 ID 解析成名称。
	EnumRefs(ctx context.Context, ids []int64) ([]Enum, error)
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

// Models 查询指定项目下的数据模型，按 ID 倒序，不分页。
// SELECT 列与需求给定的 SQL 一致；注意当前库 t_DwModel 的项目外键列实际名为
// project（varchar(255)，存项目 ID 的十进制字符串，带索引），而非 projectId，
// 直接用 projectId 会在该库报 1054 Unknown column。故这里把 int64 的项目 ID
// 转成字符串绑定，与列类型及旧版 Java 应用（project = #{projectId}）保持一致。
func (s *mysqlStore) Models(ctx context.Context, projectID int64) ([]Model, error) {
	rows, err := s.db.QueryContext(ctx,
		`select id, name, code, dwModelGroup, createTime, lastTime
from t_DwModel where project = ? and isDeleted = 'no' order by id desc;`,
		strconv.FormatInt(projectID, 10))
	if err != nil {
		return nil, fmt.Errorf("查询模型失败: %w", err)
	}
	defer rows.Close()

	out := []Model{}
	for rows.Next() {
		var (
			m            Model
			code         sql.NullString
			dwModelGroup sql.NullString
			createTime   sql.NullInt64
			lastTime     sql.NullInt64
		)
		// dwModelGroup 可能是字符型也可能是数值型外键，统一按字符串接收
		//（database/sql 支持数值到 *string 的转换），预留后续分组功能使用。
		if err := rows.Scan(&m.ID, &m.Name, &code, &dwModelGroup, &createTime, &lastTime); err != nil {
			return nil, fmt.Errorf("读取模型失败: %w", err)
		}
		m.Code = code.String
		m.DwModelGroup = dwModelGroup.String
		m.CreateTime = createTime.Int64
		m.LastTime = lastTime.Int64
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取模型失败: %w", err)
	}
	return out, nil
}

// ModelGroups 按分组 ID 查询 t_DwModelGroup 的 id 与 name，按 ID 倒序。
// 分组 ID 由调用方从本项目模型数据的 dwModelGroup 去重得到，这里不再对模型表做子查询。
func (s *mysqlStore) ModelGroups(ctx context.Context, ids []int64) ([]ModelGroup, error) {
	if len(ids) == 0 {
		return []ModelGroup{}, nil
	}
	args := make([]any, len(ids))
	marks := make([]string, len(ids))
	for i, id := range ids {
		args[i] = id
		marks[i] = "?"
	}
	rows, err := s.db.QueryContext(ctx,
		`select id, name from t_DwModelGroup
where isDeleted = 'no' and id in (`+strings.Join(marks, ",")+`)
order by sortNo asc;`, args...)
	if err != nil {
		return nil, fmt.Errorf("查询模型分组失败: %w", err)
	}
	defer rows.Close()

	out := []ModelGroup{}
	for rows.Next() {
		var (
			g    ModelGroup
			name sql.NullString
		)
		if err := rows.Scan(&g.ID, &name); err != nil {
			return nil, fmt.Errorf("读取模型分组失败: %w", err)
		}
		g.Name = name.String
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取模型分组失败: %w", err)
	}
	return out, nil
}

// Enums 查询指定项目下的枚举，按 ID 倒序，不分页。
// 与 Models 一样，t_DwEnum 的项目外键列 project 在不同版本库里可能是字符型，
// 统一按十进制字符串绑定，数值型列与字符串参数比较时会自动转换，
// 两种情况都能命中索引。
func (s *mysqlStore) Enums(ctx context.Context, projectID int64) ([]Enum, error) {
	rows, err := s.db.QueryContext(ctx,
		`select id,createTime,lastTime,name,code from t_DwEnum where project = ? and isDeleted = 'no' order by id desc;`,
		strconv.FormatInt(projectID, 10))
	if err != nil {
		return nil, fmt.Errorf("查询枚举失败: %w", err)
	}
	defer rows.Close()

	out := []Enum{}
	for rows.Next() {
		var (
			e          Enum
			name       sql.NullString
			code       sql.NullString
			createTime sql.NullInt64
			lastTime   sql.NullInt64
		)
		if err := rows.Scan(&e.ID, &createTime, &lastTime, &name, &code); err != nil {
			return nil, fmt.Errorf("读取枚举失败: %w", err)
		}
		e.Name = name.String
		e.Code = code.String
		e.CreateTime = createTime.Int64
		e.LastTime = lastTime.Int64
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取枚举失败: %w", err)
	}
	return out, nil
}

// EnumAttrs 查询指定枚举的取值属性，按 ID 倒序，不分页。
// 与 Models 一样，dwEnum 外键列在不同版本库里可能是字符型，统一按十进制字符串绑定，
// 数值型列与字符串参数比较时会自动转换，两种情况都能命中索引。
func (s *mysqlStore) EnumAttrs(ctx context.Context, enumID int64) ([]EnumAttr, error) {
	rows, err := s.db.QueryContext(ctx,
		`select id,name,code,sortNo,colorValue,createTime,lastTime
from t_DwEnumAttr where dwEnum = ? and isDeleted = 'no' order by id desc;`,
		strconv.FormatInt(enumID, 10))
	if err != nil {
		return nil, fmt.Errorf("查询枚举属性失败: %w", err)
	}
	defer rows.Close()

	out := []EnumAttr{}
	for rows.Next() {
		var (
			a          EnumAttr
			name       sql.NullString
			code       sql.NullString
			sortNo     sql.NullString
			colorValue sql.NullString
			createTime sql.NullInt64
			lastTime   sql.NullInt64
		)
		if err := rows.Scan(&a.ID, &name, &code, &sortNo, &colorValue,
			&createTime, &lastTime); err != nil {
			return nil, fmt.Errorf("读取枚举属性失败: %w", err)
		}
		a.Name = name.String
		a.Code = code.String
		a.SortNo = sortNo.String
		a.ColorValue = colorValue.String
		a.CreateTime = createTime.Int64
		a.LastTime = lastTime.Int64
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取枚举属性失败: %w", err)
	}
	return out, nil
}

// ModelAttrs 查询指定模型的字段属性，按 ID 倒序，不分页。
// 与 Models 一样，dwModel 外键列在不同版本库里可能是字符型，统一按十进制字符串绑定，
// 数值型列与字符串参数比较时 MySQL 会自动转换，两种情况都能命中索引。
func (s *mysqlStore) ModelAttrs(ctx context.Context, modelID int64) ([]ModelAttr, error) {
	rows, err := s.db.QueryContext(ctx,
		`select id,createTime,lastTime,name,code,maxLength,defaultValue,joinType,dwEnum,dwModelJoin,dwJavaType
from t_DwModelAttr where dwModel = ? and isDeleted = 'no' order by id desc;`,
		strconv.FormatInt(modelID, 10))
	if err != nil {
		return nil, fmt.Errorf("查询模型属性失败: %w", err)
	}
	defer rows.Close()

	out := []ModelAttr{}
	for rows.Next() {
		var (
			a            ModelAttr
			name         sql.NullString
			code         sql.NullString
			maxLength    sql.NullString
			defaultValue sql.NullString
			joinType     sql.NullString
			dwEnum       sql.NullString
			dwModelJoin  sql.NullString
			dwJavaType   sql.NullString
			createTime   sql.NullInt64
			lastTime     sql.NullInt64
		)
		if err := rows.Scan(&a.ID, &createTime, &lastTime, &name, &code, &maxLength,
			&defaultValue, &joinType, &dwEnum, &dwModelJoin, &dwJavaType); err != nil {
			return nil, fmt.Errorf("读取模型属性失败: %w", err)
		}
		a.Name = name.String
		a.Code = code.String
		a.MaxLength = maxLength.String
		a.DefaultValue = defaultValue.String
		a.JoinType = joinType.String
		a.DwEnum = dwEnum.String
		a.DwModelJoin = dwModelJoin.String
		a.DwJavaType = dwJavaType.String
		a.CreateTime = createTime.Int64
		a.LastTime = lastTime.Int64
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取模型属性失败: %w", err)
	}
	return out, nil
}

// ModelRefs 按模型 ID 批量查询 t_DwModel 的 id、name、code。
// 关联模型 ID 由调用方从属性数据去重得到；这里按 IN 一次查完，避免逐条查询。
func (s *mysqlStore) ModelRefs(ctx context.Context, ids []int64) ([]ModelRef, error) {
	if len(ids) == 0 {
		return []ModelRef{}, nil
	}
	args := make([]any, len(ids))
	marks := make([]string, len(ids))
	for i, id := range ids {
		args[i] = id
		marks[i] = "?"
	}
	rows, err := s.db.QueryContext(ctx,
		`select id,name,code from t_DwModel where id in (`+strings.Join(marks, ",")+`) order by id desc;`, args...)
	if err != nil {
		return nil, fmt.Errorf("查询关联模型失败: %w", err)
	}
	defer rows.Close()

	out := []ModelRef{}
	for rows.Next() {
		var (
			r    ModelRef
			name sql.NullString
			code sql.NullString
		)
		if err := rows.Scan(&r.ID, &name, &code); err != nil {
			return nil, fmt.Errorf("读取关联模型失败: %w", err)
		}
		r.Name = name.String
		r.Code = code.String
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取关联模型失败: %w", err)
	}
	return out, nil
}

// EnumRefs 按枚举 ID 批量查询 t_DwEnum 的 id、name、code。
// 关联枚举 ID 由调用方从属性数据去重得到；这里按 IN 一次查完，避免逐条查询。
func (s *mysqlStore) EnumRefs(ctx context.Context, ids []int64) ([]Enum, error) {
	if len(ids) == 0 {
		return []Enum{}, nil
	}
	args := make([]any, len(ids))
	marks := make([]string, len(ids))
	for i, id := range ids {
		args[i] = id
		marks[i] = "?"
	}
	rows, err := s.db.QueryContext(ctx,
		`select id,name,code from t_DwEnum where id in (`+strings.Join(marks, ",")+`) order by id desc;`, args...)
	if err != nil {
		return nil, fmt.Errorf("查询关联枚举失败: %w", err)
	}
	defer rows.Close()

	out := []Enum{}
	for rows.Next() {
		var (
			e    Enum
			name sql.NullString
			code sql.NullString
		)
		if err := rows.Scan(&e.ID, &name, &code); err != nil {
			return nil, fmt.Errorf("读取关联枚举失败: %w", err)
		}
		e.Name = name.String
		e.Code = code.String
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取关联枚举失败: %w", err)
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
