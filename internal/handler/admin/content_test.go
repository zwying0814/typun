package admin

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"typun/internal/auth"
	"typun/internal/model"
)

// postForm 带会话发 POST 表单。
func postForm(engine http.Handler, path, sid string, fields map[string]string) *httptest.ResponseRecorder {
	form := url.Values{}
	for k, v := range fields {
		form.Set(k, v)
	}
	req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: sid})
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	return w
}

func getPath(engine http.Handler, path, sid string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	if sid != "" {
		req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: sid})
	}
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	return w
}

func TestArticleCreateEditDelete(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	sid, csrf := login(t, engine)

	// 创建文章
	w := postForm(engine, "/admin/articles/new", sid, map[string]string{
		"title": "我的第一篇文章", "content": "# hello", "content_type": "markdown",
		"status": "publish", "emoji": "📝", "excerpt": "摘要", "csrf": csrf,
	})
	if w.Code != http.StatusFound {
		t.Fatalf("create want 302 got %d body=%s", w.Code, w.Body.String())
	}

	var a model.Article
	if err := gdb.Where("title = ?", "我的第一篇文章").First(&a).Error; err != nil {
		t.Fatal("article should be created")
	}
	if a.Status != "publish" || a.ContentType != "markdown" {
		t.Fatalf("fields wrong: %+v", a)
	}
	if a.Slug == "" {
		t.Fatal("slug should be auto-generated")
	}

	// 前台应可见
	fw := getPath(engine, "/articles/"+a.Slug, "")
	_ = fw // 前台路由不在本测试引擎，跳过；改为直接校验 DB

	// 编辑
	w2 := postForm(engine, "/admin/articles/"+itoa(a.ID)+"/edit", sid, map[string]string{
		"title": "改过的标题", "content": "# changed", "content_type": "markdown", "status": "draft", "csrf": csrf,
	})
	if w2.Code != http.StatusFound {
		t.Fatalf("update want 302 got %d", w2.Code)
	}
	var a2 model.Article
	gdb.First(&a2, a.ID)
	if a2.Title != "改过的标题" || a2.Status != "draft" {
		t.Fatalf("update not applied: %+v", a2)
	}

	// 删除
	w3 := postForm(engine, "/admin/articles/"+itoa(a.ID)+"/delete", sid, map[string]string{"csrf": csrf})
	if w3.Code != http.StatusFound {
		t.Fatalf("delete want 302 got %d", w3.Code)
	}
	var cnt int64
	gdb.Model(&model.Article{}).Where("id = ?", a.ID).Count(&cnt)
	if cnt != 0 {
		t.Fatal("article should be deleted")
	}
}

func TestArticleSlugConflict(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	sid, csrf := login(t, engine)

	gdb.Create(&model.Article{Title: "A", Slug: "fixed-slug", Status: "publish", ContentType: "markdown"})

	w := postForm(engine, "/admin/articles/new", sid, map[string]string{
		"title": "B", "slug": "fixed-slug", "content": "x", "status": "publish", "csrf": csrf,
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("slug conflict want 400 got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "slug") {
		t.Fatal("should mention slug conflict")
	}
}

func TestMetaCRUD(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	sid, csrf := login(t, engine)

	w := postForm(engine, "/admin/metas/new", sid, map[string]string{
		"type": "category", "name": "技术", "csrf": csrf,
	})
	if w.Code != http.StatusFound {
		t.Fatalf("meta create want 302 got %d", w.Code)
	}
	var m model.Meta
	if err := gdb.Where("name = ?", "技术").First(&m).Error; err != nil {
		t.Fatal("meta should be created")
	}
	if m.Type != "category" || m.Slug == "" {
		t.Fatalf("meta fields wrong: %+v", m)
	}

	// 改名
	postForm(engine, "/admin/metas/"+itoa(m.ID)+"/edit", sid, map[string]string{
		"name": "编程", "slug": m.Slug, "csrf": csrf,
	})
	gdb.First(&m, m.ID)
	if m.Name != "编程" {
		t.Fatalf("meta rename failed: %s", m.Name)
	}
}

func TestCommentModeration(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	sid, csrf := login(t, engine)

	a := model.Article{Title: "T", Slug: "t", Status: "publish", ContentType: "markdown"}
	gdb.Create(&a)
	cm := model.Comment{ArticleID: a.ID, Author: "u", Content: "spam", Status: "pending"}
	gdb.Create(&cm)

	// 通过
	postForm(engine, "/admin/comments/"+itoa(cm.ID)+"/status", sid, map[string]string{"status": "approved", "csrf": csrf})
	var got model.Comment
	gdb.First(&got, cm.ID)
	if got.Status != "approved" {
		t.Fatalf("status want approved got %s", got.Status)
	}

	// 删除
	postForm(engine, "/admin/comments/"+itoa(cm.ID)+"/delete", sid, map[string]string{"csrf": csrf})
	var cnt int64
	gdb.Model(&model.Comment{}).Where("id = ?", cm.ID).Count(&cnt)
	if cnt != 0 {
		t.Fatal("comment should be deleted")
	}
}

func TestSettingsSave(t *testing.T) {
	engine, gdb := setupAdmin(t)
	createAdmin(t, gdb)
	sid, csrf := login(t, engine)

	w := postForm(engine, "/admin/settings", sid, map[string]string{
		"site.title": "新站点名", "site.brand": "新品牌", "csrf": csrf,
	})
	if w.Code != http.StatusFound {
		t.Fatalf("settings save want 302 got %d", w.Code)
	}
	var it model.Option
	if err := gdb.Where("name = ?", "site.title").First(&it).Error; err != nil {
		t.Fatal("option should exist")
	}
	if it.Value != "新站点名" {
		t.Fatalf("site.title want 新站点名 got %s", it.Value)
	}
}

// itoa 简易 uint -> string。
func itoa(n uint) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
