package router

import (
	"github.com/gin-gonic/gin"

	"typun/internal/auth"
	"typun/internal/handler"
	"typun/internal/handler/admin"
	"typun/internal/model"
)

// Deps 是路由所需依赖。
type Deps struct {
	Site  *handler.Site
	Admin *admin.Handler
	Auth  *auth.Service
}

// New 构建 Gin 引擎并注册全部路由。
func New(d Deps, staticDir string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), d.Auth.Middleware())
	r.Static("/static", staticDir)

	// ---- 前台 ----
	r.GET("/", d.Site.Index)
	r.GET("/articles", d.Site.Articles)
	r.GET("/category/:slug", d.Site.Category)
	r.GET("/tag/:slug", d.Site.Tag)
	r.GET("/articles/:slug", d.Site.ArticleDetail)
	r.POST("/articles/:slug/comments", d.Site.PostComment)

	r.GET("/works", d.Site.Works)
	r.GET("/links", d.Site.Links)
	r.GET("/about", d.Site.About)
	r.GET("/guestbook", d.Site.Guestbook)
	r.POST("/guestbook", d.Site.PostGuestbook)

	// ---- 后台 ----
	loginPath := "/admin/login"
	r.GET("/admin/login", d.Admin.LoginPage)
	r.POST("/admin/login", d.Admin.Login)
	r.POST("/admin/logout", d.Admin.Logout)

	// 需登录
	authed := r.Group("/admin", auth.RequireLogin(loginPath))
	authed.GET("", d.Admin.Dashboard)

	// 内容管理：admin + editor
	editGroup := r.Group("/admin", auth.RequireRole(loginPath, model.RoleAdmin, model.RoleEditor))
	editGroup.GET("/articles", d.Admin.Articles)
	editGroup.GET("/articles/new", d.Admin.ArticleNewPage)
	editGroup.POST("/articles/new", d.Admin.ArticleCreate)
	editGroup.GET("/articles/:id/edit", d.Admin.ArticleEditPage)
	editGroup.POST("/articles/:id/edit", d.Admin.ArticleUpdate)
	editGroup.POST("/articles/:id/delete", d.Admin.ArticleDelete)

	editGroup.GET("/metas", d.Admin.Metas)
	editGroup.POST("/metas/new", d.Admin.MetaCreate)
	editGroup.POST("/metas/:id/edit", d.Admin.MetaUpdate)
	editGroup.POST("/metas/:id/delete", d.Admin.MetaDelete)

	editGroup.GET("/comments", d.Admin.Comments)
	editGroup.POST("/comments/:id/status", d.Admin.CommentStatus)
	editGroup.POST("/comments/:id/delete", d.Admin.CommentDelete)

	// 用户管理与站点设置：仅管理员
	adminOnly := r.Group("/admin", auth.RequireRole(loginPath, model.RoleAdmin))
	adminOnly.GET("/users", d.Admin.Users)
	adminOnly.GET("/users/new", d.Admin.UserNewPage)
	adminOnly.POST("/users/new", d.Admin.UserCreate)
	adminOnly.GET("/users/:id/edit", d.Admin.UserEditPage)
	adminOnly.POST("/users/:id/edit", d.Admin.UserUpdate)
	adminOnly.POST("/users/:id/delete", d.Admin.UserDelete)
	adminOnly.GET("/settings", d.Admin.Settings)
	adminOnly.POST("/settings", d.Admin.SettingsSave)

	r.NoRoute(d.Site.NotFound)
	return r
}
