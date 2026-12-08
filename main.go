package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"typun/internal/auth"
	"typun/internal/config"
	"typun/internal/db"
	"typun/internal/handler"
	"typun/internal/handler/admin"
	"typun/internal/option"
	"typun/internal/render"
	"typun/internal/repo"
	"typun/internal/router"
)

func main() {
	cfg := config.Load()

	gdb, err := db.Init(cfg.DBPath)
	if err != nil {
		log.Fatalf("init db: %v", err)
	}
	db.Seed(gdb)

	if user, pass := db.SeedAdmin(gdb); user != "" && pass != "" {
		log.Printf("已创建首个管理员 用户名=%s 密码=%s （请登录后尽快修改）", user, pass)
	}

	opts := option.New(gdb)
	if err := opts.SeedDefaults(option.SiteDefaults, "site"); err != nil {
		log.Fatalf("seed options: %v", err)
	}

	gin.SetMode(ginMode(cfg.Mode))

	r := render.New(cfg.TemplateDir)
	r.Load("index.html", "articles.html", "article.html", "works.html",
		"links.html", "guestbook.html", "about.html", "404.html")
	// 后台：自包含登录页 + layout 页面
	r.LoadStandalone("admin/login.html")
	r.LoadWithLayout("admin/layout.html",
		"admin/dashboard.html", "admin/users.html", "admin/user_form.html",
		"admin/articles.html", "admin/article_form.html", "admin/metas.html",
		"admin/comments.html", "admin/settings.html")

	store := repo.New(gdb)
	site := handler.NewSite(store, opts, r)
	authSvc := auth.New(gdb)
	adminH := admin.New(store, authSvc, opts, r)

	engine := router.New(router.Deps{Site: site, Admin: adminH, Auth: authSvc}, cfg.StaticDir)

	log.Printf("typun listening on %s (db=%s)", cfg.Addr, cfg.DBPath)
	if err := engine.Run(cfg.Addr); err != nil {
		log.Fatalf("run: %v", err)
	}
}

func ginMode(m string) string {
	if m == "release" {
		return gin.ReleaseMode
	}
	return gin.DebugMode
}
