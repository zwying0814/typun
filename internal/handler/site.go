package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"typun/internal/model"
	"typun/internal/option"
	"typun/internal/render"
	"typun/internal/repo"
	"typun/internal/service"
	"typun/internal/view"
)

// Site 聚合前台所有 handler 的依赖。
type Site struct {
	store     *repo.Store
	content   *service.Content
	guestbook *service.Guestbook
	options   *option.Options
	r         *render.Renderer
}

// NewSite 构造前台 handler 集合。
func NewSite(store *repo.Store, opts *option.Options, r *render.Renderer) *Site {
	gb := service.NewGuestbook(toServiceMessages(InitialMessages))
	return &Site{
		store:     store,
		content:   service.NewContent(store),
		guestbook: gb,
		options:   opts,
		r:         r,
	}
}

func toServiceMessages(list []view.Message) []service.Message {
	out := make([]service.Message, len(list))
	for i, m := range list {
		out[i] = service.Message{Name: m.Name, Time: m.Time, Text: m.Text}
	}
	return out
}

func fromServiceMessages(list []service.Message) []view.Message {
	out := make([]view.Message, len(list))
	for i, m := range list {
		out[i] = view.Message{Name: m.Name, Time: m.Time, Text: m.Text}
	}
	return out
}

// Page 是 render.Page 的薄封装，并注入站点信息，减少 handler 内重复。
func (s *Site) Page(nav, title string, data gin.H) gin.H {
	data["Site"] = s.options.SiteInfo()
	return render.Page(nav, title, data)
}

// ---- 首页 ----
func (s *Site) Index(c *gin.Context) {
	arts := s.store.RecentPublished(5)
	s.r.Render(c, "index.html", http.StatusOK, s.Page("home", s.options.SiteInfo().Title, gin.H{
		"Posts": s.content.BuildViews(arts), "Projects": Projects,
	}))
}

// ---- 文章列表 ----
func (s *Site) Articles(c *gin.Context) {
	views := s.content.BuildViews(s.store.AllPublished())
	q := strings.TrimSpace(c.Query("q"))
	s.r.Render(c, "articles.html", http.StatusOK, s.Page("articles", "所有文章", gin.H{
		"Posts":          views,
		"AllCategories":  s.store.MetasByType("category"),
		"AllTags":        s.store.MetasByType("tag"),
		"ActiveCategory": "",
		"ShowTabs":       true,
		"Count":          view.CountMatching(views, "", q),
		"Query":          q,
	}))
}

// ---- 分类 / 标签归档 ----
func (s *Site) Category(c *gin.Context) {
	slug := c.Param("slug")
	m, err := s.store.MetaBySlug("category", slug)
	if err != nil {
		s.r.Render(c, "404.html", http.StatusNotFound, s.Page("", "页面不存在", gin.H{}))
		return
	}
	// 分类页返回“全部文章”，由前端标签页按分类过滤（对齐 ajuan 的分类切换体验）
	views := s.content.BuildViews(s.store.AllPublished())
	q := strings.TrimSpace(c.Query("q"))
	s.r.Render(c, "articles.html", http.StatusOK, s.Page("articles", m.Name, gin.H{
		"Posts":          views,
		"AllCategories":  s.store.MetasByType("category"),
		"AllTags":        s.store.MetasByType("tag"),
		"ActiveCategory": m.Slug,
		"ShowTabs":       true,
		"Count":          view.CountMatching(views, m.Slug, q),
		"Query":          q,
		"Heading":        "分类：" + m.Name,
	}))
}

func (s *Site) Tag(c *gin.Context) {
	slug := c.Param("slug")
	m, err := s.store.MetaBySlug("tag", slug)
	if err != nil {
		s.r.Render(c, "404.html", http.StatusNotFound, s.Page("", "页面不存在", gin.H{}))
		return
	}
	ids := s.store.ArticleIDsByMid(m.ID)
	views := s.content.BuildViews(s.store.PublishedByIDs(ids))
	q := strings.TrimSpace(c.Query("q"))
	s.r.Render(c, "articles.html", http.StatusOK, s.Page("articles", m.Name, gin.H{
		"Posts":          views,
		"AllCategories":  s.store.MetasByType("category"),
		"AllTags":        s.store.MetasByType("tag"),
		"ActiveCategory": "",
		"ShowTabs":       false,
		"Count":          view.CountMatching(views, "", q),
		"Query":          q,
		"Heading":        "标签：#" + m.Name,
	}))
}

// ---- 文章详情 ----
func (s *Site) ArticleDetail(c *gin.Context) {
	a, err := s.store.PublishedBySlug(c.Param("slug"))
	if err != nil {
		s.r.Render(c, "404.html", http.StatusNotFound, s.Page("", "页面不存在", gin.H{}))
		return
	}
	v := s.content.BuildDetail(a)
	s.r.Render(c, "article.html", http.StatusOK, s.Page("articles", a.Title, gin.H{"Article": v}))
}

// ---- 提交评论（htmx 局部替换评论列表）----
func (s *Site) PostComment(c *gin.Context) {
	a, err := s.store.AnyBySlug(c.Param("slug"))
	if err != nil {
		c.String(http.StatusNotFound, "article not found")
		return
	}
	author := strings.TrimSpace(c.PostForm("author"))
	if author == "" {
		author = "匿名"
	}
	content := strings.TrimSpace(c.PostForm("content"))
	if content == "" {
		c.String(http.StatusBadRequest, "评论内容不能为空")
		return
	}
	mail := strings.TrimSpace(c.PostForm("mail"))

	cm := &model.Comment{ArticleID: a.ID, Author: author, Mail: mail, Content: content, Status: "approved"}
	if err := s.store.CreateComment(cm); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}
	s.store.UpdateArticleCommentNum(a.ID, s.store.CountApprovedComments(a.ID))

	v := s.content.BuildDetail(a)
	s.r.RenderNamed(c, "article.html", "comments", gin.H{"Article": v})
}

// ---- 其他静态页 ----
func (s *Site) Works(c *gin.Context) {
	s.r.Render(c, "works.html", http.StatusOK, s.Page("works", "作品", gin.H{"Projects": Projects}))
}

func (s *Site) Links(c *gin.Context) {
	s.r.Render(c, "links.html", http.StatusOK, s.Page("links", "好站", gin.H{"Sites": Sites}))
}

func (s *Site) About(c *gin.Context) {
	s.r.Render(c, "about.html", http.StatusOK, s.Page("about", "关于", gin.H{}))
}

// ---- 留言板 ----
func (s *Site) Guestbook(c *gin.Context) {
	s.r.Render(c, "guestbook.html", http.StatusOK, s.Page("guestbook", "留言板", gin.H{
		"Messages": fromServiceMessages(s.guestbook.List()),
	}))
}

func (s *Site) PostGuestbook(c *gin.Context) {
	s.guestbook.Add(c.PostForm("name"), c.PostForm("message"))
	s.r.RenderNamed(c, "guestbook.html", "msglist", gin.H{
		"Messages": fromServiceMessages(s.guestbook.List()),
	})
}

// ---- 404 ----
func (s *Site) NotFound(c *gin.Context) {
	s.r.Render(c, "404.html", http.StatusNotFound, s.Page("", "页面不存在", gin.H{}))
}
