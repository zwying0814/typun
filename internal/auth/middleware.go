package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"typun/internal/model"
)

// 上下文键。
const (
	CtxUser    = "auth_user"
	CtxSession = "auth_session"
)

// Middleware 解析会话，把用户放进上下文。无论是否有登录都不拦截，
// 便于前台/后台共用；未登录与否由 RequireLogin 判定。
func (s *Service) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie(SessionCookie)
		if token != "" {
			sess, user, err := s.LookupSession(token)
			if err == nil && user != nil {
				c.Set(CtxUser, user)
				c.Set(CtxSession, sess)
			}
		}
		c.Next()
	}
}

// RequireLogin 要求已登录，否则跳转登录页。
func RequireLogin(loginPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := CurrentUser(c); !ok {
			c.Redirect(http.StatusFound, loginPath)
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireRole 要求用户角色在 allowed 内。未满足：已登录则 403，未登录则跳转。
func RequireRole(loginPath string, allowed ...string) gin.HandlerFunc {
	set := make(map[string]bool, len(allowed))
	for _, r := range allowed {
		set[r] = true
	}
	return func(c *gin.Context) {
		u, ok := CurrentUser(c)
		if !ok {
			c.Redirect(http.StatusFound, loginPath)
			c.Abort()
			return
		}
		if !set[u.Role] {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}

// RequireAdmin 是 RequireRole 的快捷方式。
func RequireAdmin(loginPath string) gin.HandlerFunc {
	return RequireRole(loginPath, model.RoleAdmin)
}

// RequireEdit 要求 admin 或 editor。
func RequireEdit(loginPath string) gin.HandlerFunc {
	return RequireRole(loginPath, model.RoleAdmin, model.RoleEditor)
}

// CurrentUser 从上下文取当前用户。
func CurrentUser(c *gin.Context) (*model.User, bool) {
	v, ok := c.Get(CtxUser)
	if !ok {
		return nil, false
	}
	u, ok := v.(*model.User)
	return u, ok && u != nil
}

// CurrentSession 从上下文取当前会话。
func CurrentSession(c *gin.Context) (*model.Session, bool) {
	v, ok := c.Get(CtxSession)
	if !ok {
		return nil, false
	}
	s, ok := v.(*model.Session)
	return s, ok && s != nil
}
