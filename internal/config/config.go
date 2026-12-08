package config

import (
	"os"
	"strconv"
)

// Config 是站点运行配置。P0 阶段先覆盖最关键的几项，
// 从环境变量读取并提供合理默认值，避免硬编码在 main 中。
// 后续 P0-2/P0-3 可扩展为文件 + 数据库 Options。
type Config struct {
	Addr        string // HTTP 监听地址，如 ":8080"
	DBPath      string // SQLite 文件路径
	StaticDir   string // 静态资源目录
	TemplateDir string // 模板目录
	Mode        string // gin 模式：debug / release
}

// Load 从环境变量构造配置，全部提供默认值。
func Load() Config {
	return Config{
		Addr:        env("TYPUN_ADDR", ":8080"),
		DBPath:      env("TYPUN_DB", "data/blog.db"),
		StaticDir:   env("TYPUN_STATIC", "./static"),
		TemplateDir: env("TYPUN_TEMPLATES", "templates"),
		Mode:        env("TYPUN_MODE", "debug"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// EnvInt 读取整型环境变量，解析失败或未设置时返回默认值。
func EnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
