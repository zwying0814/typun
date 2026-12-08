package option

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"typun/internal/model"
)

func newTestOptions(t *testing.T) (*Options, *gorm.DB) {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	gdb.AutoMigrate(&model.Option{})
	gdb.Exec("DELETE FROM options")
	return New(gdb), gdb
}

func TestSeedDefaultsNoOverwrite(t *testing.T) {
	o, _ := newTestOptions(t)
	if err := o.SeedDefaults(SiteDefaults, "site"); err != nil {
		t.Fatal(err)
	}
	// 用户改了一项
	if err := o.Set("site.title", "我的站", "site"); err != nil {
		t.Fatal(err)
	}
	// 再次 seed 不应覆盖用户改过的值
	if err := o.SeedDefaults(SiteDefaults, "site"); err != nil {
		t.Fatal(err)
	}
	if got := o.Get("site.title"); got != "我的站" {
		t.Fatalf("seed should not overwrite user value, got %q", got)
	}
}

func TestSetGetInvalidatesCache(t *testing.T) {
	o, _ := newTestOptions(t)
	if err := o.SeedDefaults(SiteDefaults, "site"); err != nil {
		t.Fatal(err)
	}
	// 先读一次建立缓存
	_ = o.Get("site.title")
	if err := o.Set("site.title", "新标题", "site"); err != nil {
		t.Fatal(err)
	}
	// 缓存应已失效，读到新值
	if got := o.Get("site.title"); got != "新标题" {
		t.Fatalf("after Set want 新标题 got %q", got)
	}
}

func TestSetMany(t *testing.T) {
	o, gdb := newTestOptions(t)
	if err := o.SetMany(map[string]string{"a": "1", "b": "2"}, "site"); err != nil {
		t.Fatal(err)
	}
	var n int64
	gdb.Model(&model.Option{}).Count(&n)
	if n != 2 {
		t.Fatalf("want 2 rows got %d", n)
	}
	if o.Get("a") != "1" || o.Get("b") != "2" {
		t.Fatal("SetMany values wrong")
	}
}

func TestSiteInfo(t *testing.T) {
	o, _ := newTestOptions(t)
	o.SeedDefaults(SiteDefaults, "site")
	si := o.SiteInfo()
	if si.Title != "阿卷的博客" {
		t.Fatalf("Title want 阿卷的博客 got %q", si.Title)
	}
	if si.PerPage != 10 {
		t.Fatalf("PerPage want 10 got %d", si.PerPage)
	}
	if si.Email == "" || si.GitHub == "" {
		t.Fatal("Email/GitHub should be populated")
	}
}
