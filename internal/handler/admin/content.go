package admin

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"typun/internal/model"
)

// ---- 分类/标签管理 ----

func (h *Handler) Metas(c *gin.Context) {
	h.renderAdmin(c, "admin/metas.html", http.StatusOK, h.page(c, "分类与标签", gin.H{
		"Categories": h.store.MetasByType("category"),
		"Tags":       h.store.MetasByType("tag"),
	}))
}

func (h *Handler) MetaCreate(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	typ := c.PostForm("type")
	if typ != "category" && typ != "tag" {
		typ = "category"
	}
	name := strings.TrimSpace(c.PostForm("name"))
	if name != "" {
		slug := strings.TrimSpace(c.PostForm("slug"))
		if slug == "" {
			slug = genMetaSlug(name)
		}
		if !h.store.MetaSlugExists(typ, slug, 0) {
			m := &model.Meta{
				Name: name, Slug: slug, Type: typ,
				Description: strings.TrimSpace(c.PostForm("description")),
			}
			_ = h.store.CreateMeta(m)
		}
	}
	c.Redirect(http.StatusFound, "/admin/metas")
}

func (h *Handler) MetaUpdate(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	m, err := h.store.MetaByID(id)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if name := strings.TrimSpace(c.PostForm("name")); name != "" {
		m.Name = name
	}
	if slug := strings.TrimSpace(c.PostForm("slug")); slug != "" && !h.store.MetaSlugExists(m.Type, slug, id) {
		m.Slug = slug
	}
	m.Description = strings.TrimSpace(c.PostForm("description"))
	_ = h.store.UpdateMeta(&m)
	c.Redirect(http.StatusFound, "/admin/metas")
}

func (h *Handler) MetaDelete(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	_ = h.store.DeleteMeta(id)
	c.Redirect(http.StatusFound, "/admin/metas")
}

// ---- 评论管理 ----

func (h *Handler) Comments(c *gin.Context) {
	list := h.store.AllComments()
	// 附文章标题
	type row struct {
		model.Comment
		ArticleTitle string
	}
	rows := make([]row, 0, len(list))
	for _, cm := range list {
		title := ""
		if a, err := h.store.ArticleByID(cm.ArticleID); err == nil {
			title = a.Title
		}
		rows = append(rows, row{Comment: cm, ArticleTitle: title})
	}
	h.renderAdmin(c, "admin/comments.html", http.StatusOK, h.page(c, "评论管理", gin.H{
		"Comments":  rows,
		"CurStatus": c.Query("status"),
	}))
}

func (h *Handler) CommentStatus(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	status := c.PostForm("status")
	if status != "approved" && status != "pending" && status != "spam" {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	_ = h.store.UpdateCommentStatus(id, status)
	c.Redirect(http.StatusFound, "/admin/comments")
}

func (h *Handler) CommentDelete(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	_ = h.store.DeleteComment(id)
	c.Redirect(http.StatusFound, "/admin/comments")
}

// ---- 站点设置 ----

// 设置页展示的可编辑项（键 -> 标签）。
var editableSettings = []struct {
	Key, Label string
}{
	{"site.title", "站点标题"},
	{"site.brand", "品牌名"},
	{"site.brand_sub", "品牌副标题"},
	{"site.slogan", "标题后缀"},
	{"site.description", "站点描述（SEO）"},
	{"site.footer_text", "页脚版权"},
	{"site.footer_quote", "页脚标语"},
	{"site.email", "联系邮箱"},
	{"site.github", "GitHub 地址"},
	{"site.per_page", "列表每页条数"},
}

func (h *Handler) Settings(c *gin.Context) {
	vals := make(map[string]string, len(editableSettings))
	for _, it := range editableSettings {
		vals[it.Key] = h.options.Get(it.Key)
	}
	h.renderAdmin(c, "admin/settings.html", http.StatusOK, h.page(c, "站点设置", gin.H{
		"Fields": editableSettings,
		"Values": vals,
	}))
}

func (h *Handler) SettingsSave(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	kv := make(map[string]string, len(editableSettings))
	for _, it := range editableSettings {
		if v, ok := c.GetPostForm(it.Key); ok {
			kv[it.Key] = strings.TrimSpace(v)
		}
	}
	if err := h.options.SetMany(kv, "site"); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Redirect(http.StatusFound, "/admin/settings")
}
