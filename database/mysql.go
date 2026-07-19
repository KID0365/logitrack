package database

import (
	"fmt"

	"logitrack/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DSN 可以理解为“数据库连接地址”，由运行时配置动态生成。
// 凭据只从环境变量读取，不应以完整连接字符串写入源码或日志。
// charset=utf8mb4         字符编码
// parseTime=True          将时间读取为 time.Time
// loc=Local               使用本地时区

// ConnectMySQL 创建并验证 MySQL 数据库连接。
func ConnectMySQL(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open mysql connection: %w", err)
	}

	// 获取 GORM 底层使用的 database/sql 连接对象。
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql database: %w", err)
	}

	// 主动验证数据库是否真的可以连接。
	// sqlDB.Ping()：为什么还要 Ping
	// gorm.Open 完成初始化，不代表数据库账号、密码和网络一定完全正确
	// Ping() 相当于主动问 MySQL：你真的能收到我的请求吗？
	// 这样服务启动时就能尽早发现配置错误，而不是等第一个接口查询数据库时才报错
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}
