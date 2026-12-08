package admin

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"typun/internal/auth"
	"typun/internal/model"
	"typun/internal/option"
	"typun/internal/render"
	"typun/internal/repo"
	"typun/internal/view"
)

// Handler 聚合后台依赖。
type Handler struct {
	store   *repo.Store
	auth    *auth.Service
	options *option.Options
	r       *render.Renderer
}

func New(store *repo.Store, a *auth.Service, opts *option.Options, r *render.Renderer) *Handler {
	return &Handler{store: store, auth: a, options: opts, r: r}
}

// page 组装后台页面公共数据：当前用户 + CSRF + 站点信息。
func (h *Handler) page(c *gin.Context, title string, data gin.H) gin.H {
	if data == nil {
		data = gin.H{}
	}
	if u, ok := auth.CurrentUser(c); ok {
		data["User"] = u
	}
	if s, ok := auth.CurrentSession(c); ok {
		data["CSRF"] = s.CSRFToken
	}
	data["Site"] = h.options.SiteInfo()
	data["Title"] = title
	// 默认 CSRF 用于表单隐藏域
	if _, ok := data["CSRF"]; !ok {
		data["CSRF"] = ""
	}
	return data
}

// renderAdmin 用后台 layout 渲染。
func (h *Handler) renderAdmin(c *gin.Context, name string, status int, data gin.H) {
	h.r.RenderLayout(c, name, "admin/layout.html", status, data)
}

// checkCSRF 对所有写操作校验 CSRF；失败中止并返回 403。
func (h *Handler) checkCSRF(c *gin.Context) bool {
	sess, ok := auth.CurrentSession(c)
	if !ok || !auth.VerifyCSRF(sess, c.PostForm("csrf")) {
		c.AbortWithStatus(http.StatusForbidden)
		return false
	}
	return true
}

// renderLogin 用自包含登录页渲染。
func (h *Handler) renderLogin(c *gin.Context, status int, data gin.H) {
	data["Site"] = h.options.SiteInfo()
	if _, ok := data["Title"]; !ok {
		data["Title"] = "登录"
	}
	h.r.RenderStandalone(c, "admin/login.html", status, data)
}

// ---- 登录 ----

func (h *Handler) LoginPage(c *gin.Context) {
	if _, ok := auth.CurrentUser(c); ok {
		c.Redirect(http.StatusFound, "/admin")
		return
	}
	h.renderLogin(c, http.StatusOK, gin.H{})
}

func (h *Handler) Login(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	pass := c.PostForm("password")

	u, err := h.auth.Authenticate(name, pass)
	if err != nil {
		status := http.StatusUnauthorized
		msg := err.Error()
		if err == auth.ErrUserDisabled {
			status = http.StatusForbidden
		}
		h.renderLogin(c, status, gin.H{"Error": msg, "Name": name})
		return
	}

	token, csrf, err := h.auth.CreateSession(u.ID)
	if err != nil {
		h.renderLogin(c, http.StatusInternalServerError, gin.H{"Error": "会话创建失败"})
		return
	}
	h.setSessionCookies(c, token, csrf)
	c.Redirect(http.StatusFound, "/admin")
}

func (h *Handler) Logout(c *gin.Context) {
	if sess, ok := auth.CurrentSession(c); ok {
		h.auth.DestroySession(sess.Token)
	}
	h.clearSessionCookies(c)
	c.Redirect(http.StatusFound, "/admin/login")
}

func (h *Handler) setSessionCookies(c *gin.Context, token, csrf string) {
	// HttpOnly 防 JS 读取；SameSite=Lax 防基础 CSRF；生产应为 Secure。
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.SessionCookie, token, int(auth.SessionTTL.Seconds()), "/", "", false, true)
	c.SetCookie(auth.CSRFCookie, csrf, int(auth.SessionTTL.Seconds()), "/", "", false, false)
}

func (h *Handler) clearSessionCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.SessionCookie, "", -1, "/", "", false, true)
	c.SetCookie(auth.CSRFCookie, "", -1, "/", "", false, false)
}

// ---- 仪表盘 ----

func (h *Handler) Dashboard(c *gin.Context) {
	stats := gin.H{
		"Users":    h.store.CountUsers(),
		"Articles": len(h.store.AllPublished()),
	}
	h.renderAdmin(c, "admin/dashboard.html", http.StatusOK, h.page(c, "仪表盘", gin.H{"Stats": stats}))
}

// ---- 用户管理 ----

func (h *Handler) Users(c *gin.Context) {
	h.renderAdmin(c, "admin/users.html", http.StatusOK, h.page(c, "用户管理", gin.H{
		"Users": h.store.AllUsers(),
		"Roles": view.RoleOptions(),
	}))
}

func (h *Handler) UserNewPage(c *gin.Context) {
	h.renderAdmin(c, "admin/user_form.html", http.StatusOK, h.page(c, "新建用户", gin.H{
		"Roles": view.RoleOptions(),
		"Mode":  "create",
	}))
}

func (h *Handler) UserCreate(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	name := strings.TrimSpace(c.PostForm("name"))
	pass := c.PostForm("password")
	role := c.PostForm("role")
	if name == "" || pass == "" {
		h.renderAdmin(c, "admin/user_form.html", http.StatusBadRequest, h.page(c, "新建用户", gin.H{
			"Error": "用户名和密码不能为空", "Roles": view.RoleOptions(), "Mode": "create", "Name": name,
		}))
		return
	}
	if _, err := h.store.UserByName(name); err == nil {
		h.renderAdmin(c, "admin/user_form.html", http.StatusBadRequest, h.page(c, "新建用户", gin.H{
			"Error": "用户名已存在", "Roles": view.RoleOptions(), "Mode": "create", "Name": name,
		}))
		return
	}
	hash, err := auth.HashPassword(pass)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	u := &model.User{
		Name:       name,
		ScreenName: strings.TrimSpace(c.PostForm("screen_name")),
		Mail:       strings.TrimSpace(c.PostForm("mail")),
		Password:   hash,
		Role:       normalizeRole(role),
		Status:     "active",
	}
	if u.ScreenName == "" {
		u.ScreenName = name
	}
	if err := h.store.CreateUser(u); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

func (h *Handler) UserEditPage(c *gin.Context) {
	id := parseID(c.Param("id"))
	u, err := h.store.UserByID(id)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	h.renderAdmin(c, "admin/user_form.html", http.StatusOK, h.page(c, "编辑用户", gin.H{
		"Roles": view.RoleOptions(),
		"Mode":  "edit",
		"Edit":  u,
	}))
}

func (h *Handler) UserUpdate(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	u, err := h.store.UserByID(id)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	u.ScreenName = strings.TrimSpace(c.PostForm("screen_name"))
	u.Mail = strings.TrimSpace(c.PostForm("mail"))
	if role := c.PostForm("role"); role != "" {
		// 防呆：不允许通过编辑把自己降级成非 admin（避免锁死自己）—— 交由业务层在路由层控制
		u.Role = normalizeRole(role)
	}
	if pass := c.PostForm("password"); pass != "" {
		hash, err := auth.HashPassword(pass)
		if err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		u.Password = hash
	}
	if err := h.store.UpdateUser(&u); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

func (h *Handler) UserDelete(c *gin.Context) {
	if !h.checkCSRF(c) {
		return
	}
	id := parseID(c.Param("id"))
	// 不能删自己
	if me, ok := auth.CurrentUser(c); ok && me.ID == id {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	// 不能删掉最后一个管理员
	if u, err := h.store.UserByID(id); err == nil && u.IsAdmin() {
		if h.countActiveAdmins() <= 1 {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
	}
	if err := h.store.DeleteUser(id); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

func (h *Handler) countActiveAdmins() int {
	n := 0
	for _, u := range h.store.AllUsers() {
		if u.IsAdmin() && u.Status == "active" {
			n++
		}
	}
	return n
}

func normalizeRole(r string) string {
	switch r {
	case model.RoleAdmin, model.RoleEditor, model.RoleContributor, model.RoleVisitor:
		return r
	default:
		return model.RoleContributor
	}
}

func parseID(s string) uint {
	n, _ := strconv.ParseUint(s, 10, 64)
	return uint(n)
}
