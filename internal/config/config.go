package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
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

// Load 先加载 .env（若存在），再从环境变量构造配置，全部提供默认值。
// 已存在的系统环境变量优先于 .env 中的同名项。
func Load() Config {
	loadDotEnv(defaultEnvFile())
	return Config{
		Addr:        env("TYPUN_ADDR", ":8080"),
		DBPath:      env("TYPUN_DB", "data/blog.db"),
		StaticDir:   env("TYPUN_STATIC", "./static"),
		TemplateDir: env("TYPUN_TEMPLATES", "templates"),
		Mode:        env("TYPUN_MODE", "debug"),
	}
}

// defaultEnvFile 返回 .env 文件路径，可用 TYPUN_ENV_FILE 覆盖。
func defaultEnvFile() string {
	if v := os.Getenv("TYPUN_ENV_FILE"); v != "" {
		return v
	}
	return ".env"
}

// loadDotEnv 解析并加载 .env 文件。文件不存在时静默返回（不报错）。
// 规则：
//   - 每行 KEY=VALUE；忽略空行与以 # 开头的注释行
//   - 支持前缀 export KEY=VALUE
//   - 值可被单引号或双引号包裹；双引号内支持 \n \t \" \\ 转义
//   - 已存在于进程环境中的 KEY 不会被覆盖（env 优先）
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // 文件不存在或无权限：静默忽略
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	first := true
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		// 兼容 Windows 编辑器写入的 UTF-8 BOM（仅首行可能出现）
		if first {
			line = strings.TrimPrefix(line, "\ufeff")
			first = false
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 去掉可选的 export 前缀
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(line[len("export "):])
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue // 非 KEY=VALUE 行，跳过
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if key == "" {
			continue
		}
		val = unquoteValue(val)
		// 已存在的环境变量优先，不覆盖
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, val)
	}
}

// unquoteValue 去除引号并处理双引号内的转义。
func unquoteValue(v string) string {
	if len(v) >= 2 {
		if v[0] == '"' && v[len(v)-1] == '"' {
			inner := v[1 : len(v)-1]
			return unescapeDoubleQuoted(inner)
		}
		if v[0] == '\'' && v[len(v)-1] == '\'' {
			return v[1 : len(v)-1] // 单引号内原样，不转义
		}
	}
	// 未加引号：去掉行内注释（空格 + # 之后）
	if i := strings.Index(v, " #"); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	return v
}

// unescapeDoubleQuoted 处理双引号内的常见转义序列。
func unescapeDoubleQuoted(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			case 't':
				b.WriteByte('\t')
				i++
				continue
			case '"':
				b.WriteByte('"')
				i++
				continue
			case '\\':
				b.WriteByte('\\')
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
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
