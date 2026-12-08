package router

import (
	"github.com/gin-gonic/gin"

	"typun/internal/handler"
)

// New 构建 Gin 引擎并注册全部路由。
func New(site *handler.Site, staticDir string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Static("/static", staticDir)

	r.GET("/", site.Index)
	r.GET("/articles", site.Articles)
	r.GET("/category/:slug", site.Category)
	r.GET("/tag/:slug", site.Tag)
	r.GET("/articles/:slug", site.ArticleDetail)
	r.POST("/articles/:slug/comments", site.PostComment)

	r.GET("/works", site.Works)
	r.GET("/links", site.Links)
	r.GET("/about", site.About)
	r.GET("/guestbook", site.Guestbook)
	r.POST("/guestbook", site.PostGuestbook)

	r.NoRoute(site.NotFound)
	return r
}
