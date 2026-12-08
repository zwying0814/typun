package db

import (
	"crypto/rand"
	"log"
	"math/big"
	"os"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"typun/internal/model"
)

// SeedAdmin 在无任何用户时创建首个管理员。
// 用户名/密码来自环境变量 TYPUN_ADMIN_USER / TYPUN_ADMIN_PASS，
// 未设置则用 admin / 随机密码（打印到日志，仅首次创建时输出）。
// 返回创建的明文密码（未创建时为空），供调用方提示用户。
func SeedAdmin(gdb *gorm.DB) (createdUser, createdPass string) {
	var n int64
	gdb.Model(&model.User{}).Count(&n)
	if n > 0 {
		return "", ""
	}

	name := os.Getenv("TYPUN_ADMIN_USER")
	if name == "" {
		name = "admin"
	}
	pass := os.Getenv("TYPUN_ADMIN_PASS")
	generated := false
	if pass == "" {
		pass = randPassword(16)
		generated = true
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("seed admin: hash password: %v", err)
		return "", ""
	}
	u := model.User{
		Name:       name,
		ScreenName: name,
		Password:   string(hash),
		Role:       model.RoleAdmin,
		Status:     "active",
	}
	if err := gdb.Create(&u).Error; err != nil {
		log.Printf("seed admin: create: %v", err)
		return "", ""
	}
	if generated {
		return name, pass
	}
	return name, ""
}

// randPassword 生成 n 个字符的随机密码（大小写+数字）。
func randPassword(n int) string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[randInt(len(charset))]
	}
	return string(b)
}

// randInt 返回 [0,max) 的密码学安全随机整数。
func randInt(max int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}
