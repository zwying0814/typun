package handler

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"typun/internal/model"
	"typun/internal/option"
	"typun/internal/render"
	"typun/internal/repo"
)

func setupTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	gdb, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	gdb.AutoMigrate(&model.Article{}, &model.Comment{}, &model.Meta{}, &model.Relationship{})
	gdb.Exec("DELETE FROM articles")
	gdb.Exec("DELETE FROM metas")
	gdb.Exec("DELETE FROM relationships")
	gdb.Exec("DELETE FROM comments")

	a := model.Article{Title: "你好", Slug: "hello", Status: "publish", ContentType: "markdown", Content: "# hi"}
	gdb.Create(&a)

	gdb.AutoMigrate(&model.Option{})
	opts := option.New(gdb)
	if err := opts.SeedDefaults(option.SiteDefaults, "site"); err != nil {
		t.Fatalf("seed options: %v", err)
	}

	// templates 位于仓库根 templates/（测试工作目录为包目录，需回退两级）
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	r := render.New(filepath.Join(root, "templates"))
	r.Load("index.html", "articles.html", "article.html", "works.html",
		"links.html", "guestbook.html", "about.html", "404.html")

	site := NewSite(repo.New(gdb), opts, r)

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.GET("/", site.Index)
	engine.GET("/articles", site.Articles)
	engine.GET("/articles/:slug", site.ArticleDetail)
	engine.POST("/articles/:slug/comments", site.PostComment)
	engine.GET("/guestbook", site.Guestbook)
	engine.POST("/guestbook", site.PostGuestbook)
	engine.NoRoute(site.NotFound)
	return engine
}

func do(method, path string, body string) *httptest.ResponseRecorder {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	w := httptest.NewRecorder()
	return w
}

func TestRoutes(t *testing.T) {
	engine := setupTestEngine(t)

	cases := []struct {
		method, path string
		wantStatus   int
		wantSubstr   string
	}{
		{"GET", "/", http.StatusOK, "你好"},
		{"GET", "/articles", http.StatusOK, "所有文章"},
		{"GET", "/articles/hello", http.StatusOK, "hi"},
		{"GET", "/articles/missing", http.StatusNotFound, "页面不存在"},
		{"GET", "/guestbook", http.StatusOK, "留言板"},
		{"GET", "/nope", http.StatusNotFound, "页面不存在"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if w.Code != tc.wantStatus {
			t.Errorf("%s %s: status want %d got %d", tc.method, tc.path, tc.wantStatus, w.Code)
		}
		if tc.wantSubstr != "" && !strings.Contains(w.Body.String(), tc.wantSubstr) {
			t.Errorf("%s %s: body missing %q", tc.method, tc.path, tc.wantSubstr)
		}
	}
}

func TestPostComment(t *testing.T) {
	engine := setupTestEngine(t)
	req := httptest.NewRequest("POST", "/articles/hello/comments",
		strings.NewReader("author=测试&content=新评论"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status want 200 got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "新评论") {
		t.Fatal("fragment should contain new comment")
	}
	if strings.Contains(w.Body.String(), "<!doctype") {
		t.Fatal("fragment should not contain full layout")
	}
}

func TestPostGuestbook(t *testing.T) {
	engine := setupTestEngine(t)
	req := httptest.NewRequest("POST", "/guestbook", strings.NewReader("name=访客&message=你好呀"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status want 200 got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "你好呀") {
		t.Fatal("guestbook fragment should contain message")
	}
}

// TestSiteInfoRendered 验证站点信息由 Options 注入模板（而非模板硬编码）。
func TestSiteInfoRendered(t *testing.T) {
	engine := setupTestEngine(t)
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	body := w.Body.String()
	if !strings.Contains(body, "Zwy.Life") {
		t.Error("title should contain Site.Slogan from options")
	}
	if !strings.Contains(body, "2020–2026 © 赵阿卷") {
		t.Error("footer should contain Site.FooterText from options")
	}
	if !strings.Contains(body, "github.com/zwying0814") {
		t.Error("footer should contain Site.GitHub from options")
	}
}
