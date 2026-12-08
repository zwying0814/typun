package render

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// Renderer 负责加载与执行页面模板。P0 保持"启动时全量解析并缓存"的既有行为，
// 后续 P4 主题机制会在此基础上改为按主题目录解析 + 热切换。
type Renderer struct {
	dir   string
	pages map[string]*template.Template
}

// New 解析 layout + 指定页面模板。
func New(dir string) *Renderer {
	return &Renderer{dir: dir, pages: map[string]*template.Template{}}
}

// Load 加载一组页面模板（需含 layout.html）。
func (r *Renderer) Load(names ...string) {
	for _, name := range names {
		r.pages[name] = template.Must(template.ParseFiles(
			filepath.Join(r.dir, "layout.html"),
			filepath.Join(r.dir, name),
		))
	}
}

// Page 组装页面公共字段（导航高亮 + 标题）。
func Page(nav, title string, data gin.H) gin.H {
	data["Nav"] = nav
	data["Title"] = title
	return data
}

// Render 用 layout 渲染整页。
func (r *Renderer) Render(c *gin.Context, name string, status int, data gin.H) {
	c.Status(status)
	if err := r.pages[name].ExecuteTemplate(c.Writer, "layout.html", data); err != nil {
		http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
	}
}

// RenderNamed 在指定页面的模板集合内执行某个命名模板（用于 htmx 局部替换）。
func (r *Renderer) RenderNamed(c *gin.Context, page, tmpl string, data any) {
	c.Status(http.StatusOK)
	if err := r.pages[page].ExecuteTemplate(c.Writer, tmpl, data); err != nil {
		http.Error(c.Writer, err.Error(), http.StatusInternalServerError)
	}
}
