package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

// Config 保存项目运行时需要的配置。
type Config struct {
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
	ServerPort string
}

// Load 从 .env 和系统环境变量中读取配置。
func Load() (*Config, error) {
	// 本地开发时读取项目根目录下的 .env。
	// 即使 .env 不存在，也可能已经通过系统环境变量提供配置，
	// 因此这里暂时不直接返回错误。
	_ = godotenv.Load() // _ = godotenv.Load() 会先把 .env 中的内容加载进当前进程的环境变量，然后我们再用 os.Getenv 读取

	cfg := &Config{
		DBUser:     os.Getenv("DB_USER"), // 表示读取名为 DB_USER 的环境变量
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBName:     os.Getenv("DB_NAME"),
		ServerPort: os.Getenv("SERVER_PORT"),
	}

	// 为非敏感配置提供默认值。
	if cfg.DBHost == "" {
		cfg.DBHost = "127.0.0.1"
	}

	if cfg.DBPort == "" {
		cfg.DBPort = "3306"
	}

	if cfg.ServerPort == "" {
		cfg.ServerPort = "8080"
	}

	if cfg.DBUser == "" {
		return nil, errors.New("DB_USER is required")
	}

	if cfg.DBName == "" {
		return nil, errors.New("DB_NAME is required")
	}

	return cfg, nil
}
