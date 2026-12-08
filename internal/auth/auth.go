package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"typun/internal/model"
)

// 会话有效期与 Cookie 名称。
const (
	SessionCookie = "typun_sid"
	CSRFCookie    = "typun_csrf" // 双提交 CSRF（可选增强，主校验在 session.CSRFToken）
	SessionTTL    = 7 * 24 * time.Hour
)

var (
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrUserDisabled       = errors.New("账号已被禁用")
)

// Service 封装用户与会话鉴权。
type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service { return &Service{db: db} }

// HashPassword 生成 bcrypt 哈希。
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword 校验明文与哈希是否匹配。
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// Authenticate 校验用户名密码，成功返回用户。
func (s *Service) Authenticate(name, plain string) (*model.User, error) {
	var u model.User
	if err := s.db.Where("name = ?", name).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !CheckPassword(u.Password, plain) {
		return nil, ErrInvalidCredentials
	}
	if u.Status != "active" {
		return nil, ErrUserDisabled
	}
	return &u, nil
}

// CreateSession 为指定用户签发会话，返回 token 与 csrf token。
func (s *Service) CreateSession(userID uint) (token, csrf string, err error) {
	token, err = randomHex(32)
	if err != nil {
		return "", "", err
	}
	csrf, err = randomHex(32)
	if err != nil {
		return "", "", err
	}
	sess := model.Session{
		Token:     token,
		UserID:    userID,
		CSRFToken: csrf,
		ExpiresAt: time.Now().Add(SessionTTL),
	}
	if err := s.db.Create(&sess).Error; err != nil {
		return "", "", err
	}
	return token, csrf, nil
}

// LookupSession 按 token 取有效会话及对应用户；过期或不存在返回错误。
func (s *Service) LookupSession(token string) (*model.Session, *model.User, error) {
	if token == "" {
		return nil, nil, gorm.ErrRecordNotFound
	}
	var sess model.Session
	if err := s.db.Where("token = ?", token).First(&sess).Error; err != nil {
		return nil, nil, err
	}
	if time.Now().After(sess.ExpiresAt) {
		s.db.Delete(&sess)
		return nil, nil, gorm.ErrRecordNotFound
	}
	var u model.User
	if err := s.db.First(&u, sess.UserID).Error; err != nil {
		return nil, nil, err
	}
	if u.Status != "active" {
		return nil, nil, ErrUserDisabled
	}
	return &sess, &u, nil
}

// DestroySession 删除会话（登出）。
func (s *Service) DestroySession(token string) {
	if token != "" {
		s.db.Where("token = ?", token).Delete(&model.Session{})
	}
}

// PurgeExpired 清理过期会话（可定期调用）。
func (s *Service) PurgeExpired() {
	s.db.Where("expires_at < ?", time.Now()).Delete(&model.Session{})
}

// VerifyCSRF 常量时间比较会话中的 csrf 与提交值。
func VerifyCSRF(sess *model.Session, submitted string) bool {
	if sess == nil || sess.CSRFToken == "" || submitted == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(sess.CSRFToken), []byte(submitted)) == 1
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
