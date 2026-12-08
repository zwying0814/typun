package config

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTempEnv 写入临时 .env 文件，返回路径。
func writeTempEnv(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, ".env")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// clearKeys 测试前后清理相关环境变量。
func clearKeys(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		os.Unsetenv(k)
	}
	t.Cleanup(func() {
		for _, k := range keys {
			os.Unsetenv(k)
		}
	})
}

func TestLoadDotEnvBasic(t *testing.T) {
	clearKeys(t, "T1_A", "T1_B", "T1_C")
	p := writeTempEnv(t, `
# 注释行
T1_A=hello
export T1_B=nihao

T1_C = with space
`)
	loadDotEnv(p)
	if got := os.Getenv("T1_A"); got != "hello" {
		t.Errorf("T1_A want hello got %q", got)
	}
	if got := os.Getenv("T1_B"); got != "nihao" {
		t.Errorf("T1_B (export) want nihao got %q", got)
	}
	if got := os.Getenv("T1_C"); got != "with space" {
		t.Errorf("T1_C want 'with space' got %q", got)
	}
}

func TestLoadDotEnvQuotes(t *testing.T) {
	clearKeys(t, "T2_DQ", "T2_SQ", "T2_ESC", "T2_HASH")
	p := writeTempEnv(t, `
T2_DQ="double quoted"
T2_SQ='single quoted'
T2_ESC="line1\nline2\tend"
T2_HASH=value # this is comment
`)
	loadDotEnv(p)
	if got := os.Getenv("T2_DQ"); got != "double quoted" {
		t.Errorf("T2_DQ want 'double quoted' got %q", got)
	}
	if got := os.Getenv("T2_SQ"); got != "single quoted" {
		t.Errorf("T2_SQ want 'single quoted' got %q", got)
	}
	if got := os.Getenv("T2_ESC"); got != "line1\nline2\tend" {
		t.Errorf("T2_ESC escape wrong got %q", got)
	}
	if got := os.Getenv("T2_HASH"); got != "value" {
		t.Errorf("T2_HASH want value got %q", got)
	}
}

func TestLoadDotEnvDoesNotOverrideExisting(t *testing.T) {
	clearKeys(t, "T3_EXIST")
	os.Setenv("T3_EXIST", "from-system")
	p := writeTempEnv(t, "T3_EXIST=from-file\n")
	loadDotEnv(p)
	if got := os.Getenv("T3_EXIST"); got != "from-system" {
		t.Errorf("existing env should win, want from-system got %q", got)
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	// 不存在的文件不应 panic 或报错
	loadDotEnv(filepath.Join(t.TempDir(), "nope.env"))
}

func TestLoadDotEnvBOM(t *testing.T) {
	clearKeys(t, "T5_BOM")
	dir := t.TempDir()
	p := filepath.Join(dir, ".env")
	// 带 UTF-8 BOM 写入
	if err := os.WriteFile(p, []byte("\ufeffT5_BOM=bomvalue\nT5_BOM2=second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loadDotEnv(p)
	if got := os.Getenv("T5_BOM"); got != "bomvalue" {
		t.Errorf("BOM line: T5_BOM want bomvalue got %q", got)
	}
	os.Unsetenv("T5_BOM2")
}

func TestLoadUsesEnvFile(t *testing.T) {
	clearKeys(t, "T4_ADDR")
	p := writeTempEnv(t, "TYPUN_ADDR=:9999\n")
	os.Setenv("TYPUN_ENV_FILE", p)
	t.Cleanup(func() { os.Unsetenv("TYPUN_ENV_FILE") })
	clearKeys(t, "TYPUN_ADDR") // 避免真实环境干扰

	cfg := Load()
	if cfg.Addr != ":9999" {
		t.Errorf("Load should pick TYPUN_ADDR from .env, want :9999 got %q", cfg.Addr)
	}
}
