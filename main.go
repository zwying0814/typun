package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"typun/internal/config"
	"typun/internal/db"
	"typun/internal/handler"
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

	opts := option.New(gdb)
	if err := opts.SeedDefaults(option.SiteDefaults, "site"); err != nil {
		log.Fatalf("seed options: %v", err)
	}

	gin.SetMode(ginMode(cfg.Mode))

	r := render.New(cfg.TemplateDir)
	r.Load("index.html", "articles.html", "article.html", "works.html",
		"links.html", "guestbook.html", "about.html", "404.html")

	store := repo.New(gdb)
	site := handler.NewSite(store, opts, r)

	engine := router.New(site, cfg.StaticDir)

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
