package admin

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"typun/internal/auth"
	"typun/internal/model"
	"typun/internal/option"
	"typun/internal/render"
	"typun/internal/repo"
)

func setupAdmin(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gdb, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for _, tb := range []string{"users", "sessions", "options", "articles", "comments", "metas", "relationships"} {
		gdb.Exec("DROP TABLE IF EXISTS " + tb)
	}
	gdb.AutoMigrate(&model.User{}, &model.Session{}, &model.Option{}, &model.Article{}, &model.Comment{}, &model.Meta{}, &model.Relationship{})

	root, _ := filepath.Abs(filepath.Join("..", "..", ".."))
	r := render.New(filepath.Join(root, "templates"))
	r.LoadStandalone("admin/login.html")
	r.LoadWithLayout("admin/layout.html", "admin/dashboard.html", "admin/users.html", "admin/user_form.html",
		"admin/articles.html", "admin/article_form.html", "admin/metas.html", "admin/comments.html", "admin/settings.html")

	store := repo.New(gdb)
	opts := option.New(gdb)
	opts.SeedDefaults(option.SiteDefaults, "site")
	a := auth.New(gdb)
	h := New(store, a, opts, r)

	engine := gin.New()
	engine.Use(gin.Recovery(), a.Middleware())
	engine.GET("/admin/login", h.LoginPage)
	engine.POST("/admin/login", h.Login)
	engine.POST("/admin/logout", h.Logout)
	grp := engine.Group("/admin", auth.RequireLogin("/admin/login"))
	grp.GET("", h.Dashboard)
	ed := engine.Group("/admin", auth.RequireRole("/admin/login", model.RoleAdmin, model.RoleEditor))
	ed.GET("/articles", h.Articles)
	ed.GET("/articles/new", h.ArticleNewPage)
	ed.POST("/articles/new", h.ArticleCreate)
	ed.GET("/articles/:id/edit", h.ArticleEditPage)
	ed.POST("/articles/:id/edit", h.ArticleUpdate)
	ed.POST("/articles/:id/delete", h.ArticleDelete)
	ed.GET("/metas", h.Metas)
	ed.POST("/metas/new", h.MetaCreate)
	ed.POST("/metas/:id/edit", h.MetaUpdate)
	ed.POST("/metas/:id/delete", h.MetaDelete)
	ed.GET("/comments", h.Comments)
	ed.POST("/comments/:id/status", h.CommentStatus)
	ed.POST("/comments/:id/delete", h.CommentDelete)
	adm := engine.Group("/admin", auth.RequireRole("/admin/login", model.RoleAdmin))
	adm.GET("/users", h.Users)
	adm.GET("/users/new", h.UserNewPage)
	adm.POST("/users/new", h.UserCreate)
	adm.GET("/users/:id/edit", h.UserEditPage)
	adm.POST("/users/:id/edit", h.UserUpdate)
	adm.POST("/users/:id/delete", h.UserDelete)
	adm.GET("/settings", h.Settings)
	adm.POST("/settings", h.SettingsSave)
	return engine, gdb
}

func createAdmin(t *testing.T, gdb *gorm.DB) *model.User {
	hash, _ := auth.HashPassword("adminpw")
	u := &model.User{Name: "root", ScreenName: "root", Password: hash, Role: model.RoleAdmin, Status: "active"}
	gdb.Create(u)
	return u
}

// login 走真实登录流程，返回登录后的 cookie（sid + csrf）。
func login(t *testing.T, engine *gin.Engine) (sid string, csrf string) {
	form := url.Values{"name": {"root"}, "password": {"adminpw"}}
	req := httptest.NewRequest("POST", "/admin/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusFound {
		t.Fatalf("login want 302 got %d body=%s", w.Code, w.Body.String())
	}
	resp := w.Result()
	for _, ck := range resp.Cookies() {
		switch ck.Name {
		case auth.SessionCookie:
			sid = ck.Value
		case auth.CSRFCookie:
			csrf = ck.Value
		}
	}
	if sid == "" {
		t.Fatal("no session cookie on login")
	}
	return sid, csrf
}

func TestUnauthenticatedRedirect(t *testing.T) {
	engine, _ := setupAdmin(t)
	req := httptest.NewRequest("GET", "/admin", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusFound {
		t.Fatalf("unauth /admin want 302 got %d", w.Code)
	}
}

func TestLoginFlowAndDashboard(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)

	req := httptest.NewRequest("POST", "/admin/login", strings.NewReader("name=root&password=adminpw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusFound {
		t.Fatalf("login want 302 got %d", w.Code)
	}
	var sid string
	for _, ck := range w.Result().Cookies() {
		if ck.Name == auth.SessionCookie {
			sid = ck.Value
		}
	}
	if sid == "" {
		t.Fatal("no session cookie")
	}

	req2 := httptest.NewRequest("GET", "/admin", nil)
	req2.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: sid})
	w2 := httptest.NewRecorder()
	engine.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("dashboard want 200 got %d body=%s", w2.Code, w2.Body.String())
	}
	if !strings.Contains(w2.Body.String(), "仪表盘") {
		t.Fatal("dashboard should render")
	}
}

func TestBadLogin(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	req := httptest.NewRequest("POST", "/admin/login", strings.NewReader("name=root&password=wrong"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("bad login want 401 got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "用户名或密码错误") {
		t.Fatal("should show error")
	}
}

func TestUserCRUDWithCSRF(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	sid, csrf := login(t, engine)

	// 无 CSRF 创建 -> 403
	req := httptest.NewRequest("POST", "/admin/users/new", strings.NewReader("name=x&password=y&role=editor"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: sid})
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("no csrf want 403 got %d", w.Code)
	}

	// 带 CSRF 创建 -> 302
	body := "name=editor1&password=pw&role=editor&csrf=" + csrf
	req2 := httptest.NewRequest("POST", "/admin/users/new", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req2.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: sid})
	w2 := httptest.NewRecorder()
	engine.ServeHTTP(w2, req2)
	if w2.Code != http.StatusFound {
		t.Fatalf("create want 302 got %d body=%s", w2.Code, w2.Body.String())
	}

	var u model.User
	if err := gdb.Where("name = ?", "editor1").First(&u).Error; err != nil {
		t.Fatal("user should be created")
	}
	if u.Role != model.RoleEditor {
		t.Fatalf("role want editor got %s", u.Role)
	}
	if !auth.CheckPassword(u.Password, "pw") {
		t.Fatal("password should be hashed correctly")
	}
}

func TestNonAdminForbidden(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	// 建一个 editor 用户并登录
	hash, _ := auth.HashPassword("epw")
	gdb.Create(&model.User{Name: "ed", ScreenName: "ed", Password: hash, Role: model.RoleEditor, Status: "active"})

	req := httptest.NewRequest("POST", "/admin/login", strings.NewReader("name=ed&password=epw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	var sid string
	for _, ck := range w.Result().Cookies() {
		if ck.Name == auth.SessionCookie {
			sid = ck.Value
		}
	}

	// editor 访问 /admin/users -> 403
	req2 := httptest.NewRequest("GET", "/admin/users", nil)
	req2.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: sid})
	w2 := httptest.NewRecorder()
	engine.ServeHTTP(w2, req2)
	if w2.Code != http.StatusForbidden {
		t.Fatalf("non-admin want 403 got %d", w2.Code)
	}
}
