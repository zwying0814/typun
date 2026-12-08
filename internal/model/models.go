package model

import "time"

// Article 参考 Typecho 的 contents 表（简化）：type=post、status 控制发布状态，
// 额外用 content_type 区分正文是 markdown 还是 html。
// 分类/标签不再是字段，而是通过 metas + relationships 多对多关联（仿 Typecho）。
type Article struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"size:255;not null"`
	Slug        string `gorm:"size:191;uniqueIndex;not null"`
	Type        string `gorm:"size:20;not null;default:post"`     // post / page（Typecho 风格）
	ContentType string `gorm:"size:20;not null;default:markdown"` // markdown / html ← 区分正文类型
	Content     string `gorm:"type:text"`
	Excerpt     string `gorm:"size:500"`
	Emoji       string `gorm:"size:16"`
	Status      string `gorm:"size:20;index;default:publish"` // publish / draft / hidden
	Author      string `gorm:"size:100;default:阿卷"`
	CommentsNum int    `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Comments    []Comment `gorm:"foreignKey:ArticleID;constraint:OnDelete:CASCADE"`
}

// Comment 参考 Typecho 的 comments 表（简化）。
type Comment struct {
	ID        uint   `gorm:"primaryKey"`
	ArticleID uint   `gorm:"index;not null"`
	Author    string `gorm:"size:100"`
	Mail      string `gorm:"size:191"`
	Content   string `gorm:"type:text"`
	Status    string `gorm:"size:20;index;default:approved"` // approved / pending / spam
	CreatedAt time.Time
}

// Meta 对应 Typecho 的 metas 表：分类(category) 与 标签(tag) 共用一张表。
type Meta struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"size:100;not null"`
	Slug        string `gorm:"size:191;index;not null"`
	Type        string `gorm:"size:20;index;not null"` // category / tag
	Description string `gorm:"size:255"`
	Count       int    `gorm:"default:0"`
	Order       int    `gorm:"default:0"`
	Parent      uint   `gorm:"default:0"`
}

// Relationship 对应 Typecho 的 relationships 表：文章(cid) ↔ 分类/标签(mid) 多对多。
type Relationship struct {
	Cid uint `gorm:"primaryKey;column:cid"`
	Mid uint `gorm:"primaryKey;column:mid"`
}
