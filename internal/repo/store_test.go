package repo

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"typun/internal/model"
)

// newTestStore 建一个内存 SQLite，迁移并写入两条最小数据。
func newTestStore(t *testing.T) *Store {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open mem db: %v", err)
	}
	if err := gdb.AutoMigrate(&model.Article{}, &model.Comment{}, &model.Meta{}, &model.Relationship{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// 每个测试用独立连接串避免共享污染：清空表
	gdb.Exec("DELETE FROM articles")
	gdb.Exec("DELETE FROM comments")
	gdb.Exec("DELETE FROM metas")
	gdb.Exec("DELETE FROM relationships")
	return New(gdb)
}

func TestArticleQueries(t *testing.T) {
	s := newTestStore(t)
	a := model.Article{Title: "T", Slug: "t", Status: "publish", ContentType: "markdown", Content: "x"}
	if err := s.db.Create(&a).Error; err != nil {
		t.Fatal(err)
	}
	// 草稿不应出现在 publish 查询里
	s.db.Create(&model.Article{Title: "D", Slug: "d", Status: "draft", ContentType: "markdown"})

	if got := len(s.AllPublished()); got != 1 {
		t.Fatalf("AllPublished want 1 got %d", got)
	}
	if _, err := s.PublishedBySlug("t"); err != nil {
		t.Fatalf("PublishedBySlug t: %v", err)
	}
	if _, err := s.PublishedBySlug("d"); err == nil {
		t.Fatal("draft should not be published")
	}
	if got := len(s.RecentPublished(5)); got != 1 {
		t.Fatalf("RecentPublished want 1 got %d", got)
	}
}

func TestMetaRelationship(t *testing.T) {
	s := newTestStore(t)
	a := model.Article{Title: "T", Slug: "t", Status: "publish", ContentType: "markdown"}
	s.db.Create(&a)
	m := model.Meta{Name: "随笔", Slug: "essay", Type: "category"}
	s.db.Create(&m)
	s.db.Create(&model.Relationship{Cid: a.ID, Mid: m.ID})

	mp := s.MetaMapByArticleIDs([]uint{a.ID})
	if len(mp[a.ID]) != 1 || mp[a.ID][0].Slug != "essay" {
		t.Fatalf("MetaMapByArticleIDs wrong: %+v", mp)
	}
	if ids := s.ArticleIDsByMid(m.ID); len(ids) != 1 || ids[0] != a.ID {
		t.Fatalf("ArticleIDsByMid wrong: %v", ids)
	}
	if got := s.MetasByType("category"); len(got) != 1 {
		t.Fatalf("MetasByType want 1 got %d", len(got))
	}
}

func TestComments(t *testing.T) {
	s := newTestStore(t)
	a := model.Article{Title: "T", Slug: "t", Status: "publish", ContentType: "markdown"}
	s.db.Create(&a)

	if err := s.CreateComment(&model.Comment{ArticleID: a.ID, Author: "u", Content: "c", Status: "approved"}); err != nil {
		t.Fatal(err)
	}
	s.CreateComment(&model.Comment{ArticleID: a.ID, Author: "u", Content: "pending", Status: "pending"})

	if n := s.CountApprovedComments(a.ID); n != 1 {
		t.Fatalf("CountApprovedComments want 1 got %d", n)
	}
	if got := len(s.ApprovedComments(a.ID)); got != 1 {
		t.Fatalf("ApprovedComments want 1 got %d", got)
	}
}
