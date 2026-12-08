package auth

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"typun/internal/model"
)

func newTestService(t *testing.T) (*Service, *gorm.DB) {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	gdb.AutoMigrate(&model.User{}, &model.Session{})
	gdb.Exec("DELETE FROM users")
	gdb.Exec("DELETE FROM sessions")
	return New(gdb), gdb
}

func makeUser(t *testing.T, gdb *gorm.DB, name, pass, role, status string) *model.User {
	hash, err := HashPassword(pass)
	if err != nil {
		t.Fatal(err)
	}
	u := &model.User{Name: name, ScreenName: name, Password: hash, Role: role, Status: status}
	if err := gdb.Create(u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func TestHashAndCheck(t *testing.T) {
	h, err := HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "secret") {
		t.Fatal("correct password should match")
	}
	if CheckPassword(h, "wrong") {
		t.Fatal("wrong password should not match")
	}
	if h == "secret" {
		t.Fatal("password must be hashed, not plaintext")
	}
}

func TestAuthenticate(t *testing.T) {
	s, gdb := newTestService(t)
	makeUser(t, gdb, "alice", "pw123", model.RoleAdmin, "active")

	if _, err := s.Authenticate("alice", "pw123"); err != nil {
		t.Fatalf("should authenticate: %v", err)
	}
	if _, err := s.Authenticate("alice", "bad"); err != ErrInvalidCredentials {
		t.Fatalf("wrong pass want ErrInvalidCredentials got %v", err)
	}
	if _, err := s.Authenticate("nobody", "x"); err != ErrInvalidCredentials {
		t.Fatalf("no user want ErrInvalidCredentials got %v", err)
	}

	makeUser(t, gdb, "bob", "pw", model.RoleEditor, "disabled")
	if _, err := s.Authenticate("bob", "pw"); err != ErrUserDisabled {
		t.Fatalf("disabled want ErrUserDisabled got %v", err)
	}
}

func TestSessionLifecycle(t *testing.T) {
	s, gdb := newTestService(t)
	u := makeUser(t, gdb, "u", "p", model.RoleAdmin, "active")

	token, csrf, err := s.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || csrf == "" {
		t.Fatal("token/csrf should not be empty")
	}

	sess, got, err := s.LookupSession(token)
	if err != nil || got.ID != u.ID {
		t.Fatalf("lookup failed: %v", err)
	}
	if !VerifyCSRF(sess, csrf) {
		t.Fatal("csrf should verify")
	}
	if VerifyCSRF(sess, "wrong") {
		t.Fatal("wrong csrf should not verify")
	}

	s.DestroySession(token)
	if _, _, err := s.LookupSession(token); err == nil {
		t.Fatal("destroyed session should not be found")
	}
}

func TestSessionExpiry(t *testing.T) {
	s, gdb := newTestService(t)
	u := makeUser(t, gdb, "u", "p", model.RoleAdmin, "active")
	token, _, _ := s.CreateSession(u.ID)
	// 手动把会话设为过期
	gdb.Model(&model.Session{}).Where("token = ?", token).Update("expires_at", time.Now().Add(-time.Hour))
	if _, _, err := s.LookupSession(token); err == nil {
		t.Fatal("expired session should be rejected")
	}
}
