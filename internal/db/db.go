package db

import (
	"log"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"typun/internal/model"
)

// DB 是全局数据库句柄。P0 保持单例以兼容现有调用，
// 后续可改为依赖注入（repo 层已基于它封装）。
var DB *gorm.DB

// Init 打开 SQLite 并自动迁移模型。返回错误而非直接退出，
// 由调用方（main）决定如何呈现。
func Init(path string) (*gorm.DB, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := gdb.AutoMigrate(&model.Article{}, &model.Comment{}, &model.Meta{}, &model.Relationship{}, &model.Option{}, &model.User{}, &model.Session{}); err != nil {
		return nil, err
	}
	DB = gdb
	return gdb, nil
}

// Seed 在空库时写入演示数据。
func Seed(gdb *gorm.DB) {
	var count int64
	gdb.Model(&model.Article{}).Count(&count)
	if count == 0 {
		seedArticles(gdb)
	}
	seedMetas(gdb)
}

func seedArticles(gdb *gorm.DB) {
	articles := seedArticleList()
	for i := range articles {
		if err := gdb.Create(&articles[i]).Error; err != nil {
			log.Fatalf("seed article: %v", err)
		}
	}
	comments := seedCommentList(articles)
	for i := range comments {
		gdb.Create(&comments[i])
	}
	gdb.Model(&model.Article{}).Where("id = ?", articles[0].ID).Update("comments_num", 2)
	gdb.Model(&model.Article{}).Where("id = ?", articles[1].ID).Update("comments_num", 1)
}

// seedMetas 仿 Typecho：分类和标签都写进 metas，用 relationships 与文章多对多关联。
func seedMetas(gdb *gorm.DB) {
	var mc int64
	gdb.Model(&model.Meta{}).Count(&mc)
	if mc > 0 {
		return
	}

	var arts []model.Article
	gdb.Find(&arts)
	bySlug := map[string]uint{}
	for _, a := range arts {
		bySlug[a.Slug] = a.ID
	}

	for i, d := range seedMetaDefs {
		m := model.Meta{Name: d.Name, Slug: d.Slug, Type: d.Type, Description: d.Desc, Order: i, Count: len(d.Slugs)}
		if err := gdb.Create(&m).Error; err != nil {
			log.Fatalf("seed meta: %v", err)
		}
		for _, s := range d.Slugs {
			if cid, ok := bySlug[s]; ok {
				gdb.FirstOrCreate(&model.Relationship{}, model.Relationship{Cid: cid, Mid: m.ID})
			}
		}
	}
}
