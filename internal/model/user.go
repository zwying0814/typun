package model

import "time"

// 角色常量（仿 Typecho 用户组）。
const (
	RoleAdmin       = "admin"       // 管理员：全部权限
	RoleEditor      = "editor"      // 编辑：管理所有文章/评论
	RoleContributor = "contributor" // 投稿者：写自己的文章
	RoleVisitor     = "visitor"     // 访客：仅前台
)

// User 是站点用户。密码以 bcrypt 哈希存储，绝不存明文。
type User struct {
	ID         uint   `gorm:"primaryKey"`
	Name       string `gorm:"size:100;uniqueIndex;not null"` // 登录名
	ScreenName string `gorm:"size:100"`                      // 显示名
	Mail       string `gorm:"size:191;index"`                // 邮箱
	Password   string `gorm:"size:255;not null"`             // bcrypt 哈希
	Role       string `gorm:"size:20;index;default:visitor"` // admin/editor/contributor/visitor
	Status     string `gorm:"size:20;index;default:active"`  // active/disabled
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// IsAdmin 判断是否管理员。
func (u *User) IsAdmin() bool { return u.Role == RoleAdmin }

// CanEdit 判断是否有内容编辑权限（admin/editor）。
func (u *User) CanEdit() bool { return u.Role == RoleAdmin || u.Role == RoleEditor }

// Session 是服务端会话（Cookie 只存随机 token，token 映射到该行）。
type Session struct {
	Token     string    `gorm:"primaryKey;size:64"` // 随机 32 字节 hex
	UserID    uint      `gorm:"index;not null"`
	CSRFToken string    `gorm:"size:64"`
	ExpiresAt time.Time `gorm:"index"`
	CreatedAt time.Time
}
