package admin

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"typun/internal/model"
)

// 文章状态常量。
const (
	StatusPublish = "publish"
	StatusDraft   = "draft"
	StatusHidden  = "hidden"
)

// articlesPage 组装文章列表数据。
func (h *Handler) Articles(c *gin.Context) {
	arts := h.store.AllArticles()
	status := c.Query("status")
	if status != "" && status != "all" {
		filtered := make([]model.Article, 0, len(arts))
		for _, a := range arts {
			if a.Status == status {
				filtered = append(filtered, a)
			}
		}
		arts = filtered
	}
	h.renderAdmin(c, "admin/articles.html", http.StatusOK, h.page(c, "文章管理", gin.H{
		"Articles":  arts,
		"CurStatus": status,
		"CanEdit":   true,
	}))
}

func (h *Handler) ArticleNewPage(c *gin.Context) {
	h.renderAdmin(c, "admin/article_form.html", http.StatusOK, h.page(c, "新建文章", gin.H{
		"Mode":       "create",
		"Categories": h.store.MetasByType("category"),
		"Tags":       h.store.MetasByType("tag"),
	}))
}

func (h *Handler) ArticleEditPage(c *gin.Context) {
	id := parseID(c.Param("id"))
	a, err := h.store.ArticleByID(id)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	metaIDs := h.store.MetaIDsOfArticle(id)
	metaSet := make(map[uint]bool, len(metaIDs))
	for _, mid := range metaIDs {
		metaSet[mid] = true
	}
	h.renderAdmin(c, "admin/article_form.html", http.StatusOK, h.page(c, "编辑文章", gin.H{
		"Mode":       "edit",
		"Edit":       a,
		"MetaSet":    metaSet,
		"Categories": h.store.MetasByType("category"),
		"Tags":       h.store.MetasByType("tag"),
	}))
}

func (h *Handler) ArticleCreate(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	a, errMsg := h.buildArticleFromForm(c, nil, 0)
	if errMsg != "" {
		h.renderAdmin(c, "admin/article_form.html", http.StatusBadRequest, h.page(c, "新建文章", gin.H{
			"Error": errMsg, "Mode": "create",
			"Categories": h.store.MetasByType("category"),
			"Tags":       h.store.MetasByType("tag"),
		}))
		return
	}
	if err := h.store.CreateArticle(a); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	h.saveArticleMetas(c, a.ID)
	c.Redirect(http.StatusFound, "/admin/articles")
}

func (h *Handler) ArticleUpdate(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	existing, err := h.store.ArticleByID(id)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	a, errMsg := h.buildArticleFromForm(c, &existing, id)
	if errMsg != "" {
		h.renderAdmin(c, "admin/article_form.html", http.StatusBadRequest, h.page(c, "编辑文章", gin.H{
			"Error": errMsg, "Mode": "edit", "Edit": existing,
			"Categories": h.store.MetasByType("category"),
			"Tags":       h.store.MetasByType("tag"),
		}))
		return
	}
	if err := h.store.UpdateArticle(a); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	h.saveArticleMetas(c, a.ID)
	c.Redirect(http.StatusFound, "/admin/articles")
}

func (h *Handler) ArticleDelete(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	if err := h.store.DeleteArticle(id); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Redirect(http.StatusFound, "/admin/articles")
}

// buildArticleFromForm 从表单构造文章对象；existing 非空则在其上修改。
// 返回 (文章, 错误消息)；错误消息非空表示校验失败。
func (h *Handler) buildArticleFromForm(c *gin.Context, existing *model.Article, excludeID uint) (*model.Article, string) {
	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		return nil, "标题不能为空"
	}
	content := c.PostForm("content")
	contentType := c.PostForm("content_type")
	if contentType != "html" {
		contentType = "markdown"
	}
	status := c.PostForm("status")
	if status != StatusPublish && status != StatusDraft && status != StatusHidden {
		status = StatusDraft
	}

	slug := strings.TrimSpace(c.PostForm("slug"))
	if slug == "" {
		slug = genSlug(title)
	}
	if h.store.SlugExists(slug, excludeID) {
		return nil, "slug 已被占用，请换一个"
	}

	var a model.Article
	if existing != nil {
		a = *existing
	}
	a.Title = title
	a.Slug = slug
	a.Content = content
	a.ContentType = contentType
	a.Excerpt = strings.TrimSpace(c.PostForm("excerpt"))
	a.Emoji = strings.TrimSpace(c.PostForm("emoji"))
	a.Status = status
	if a.Author == "" {
		a.Author = "阿卷"
	}
	a.Type = "post"
	return &a, ""
}

// saveArticleMetas 保存文章所选分类/标签。
func (h *Handler) saveArticleMetas(c *gin.Context, articleID uint) {
	mids := c.PostFormArray("metas")
	ids := make([]uint, 0, len(mids))
	for _, s := range mids {
		if n := parseID(s); n > 0 {
			ids = append(ids, n)
		}
	}
	_ = h.store.SetArticleMetas(articleID, ids)
}

// genSlug 由标题生成 slug：ASCII 字母数字保留，中文等转 '-'，加时间后缀保证唯一性。
func genSlug(title string) string {
	base := slugBase(title)
	if base == "" {
		base = "post"
	}
	// 加短时间后缀，保证唯一（同标题也不会冲突）
	return fmt.Sprintf("%s-%s", base, time.Now().Format("20060102150405"))
}

// genMetaSlug 为分类/标签生成 slug：不带时间后缀，纯中文时用稳定短哈希兜底。
func genMetaSlug(name string) string {
	if base := slugBase(name); base != "" {
		return base
	}
	return fmt.Sprintf("m-%08x", fnv32(name))
}

// slugBase 提取标题中的 ASCII slug 部分；无 ASCII 时返回空串。
func slugBase(title string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(title) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case r == ' ' || r == '-' || r == '_' || r == '.':
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// fnv32 计算 FNV-1a 32 位哈希，用于生成稳定的中文 slug。
func fnv32(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}
