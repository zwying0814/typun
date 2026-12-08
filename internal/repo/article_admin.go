package repo

import (
	"gorm.io/gorm"

	"typun/internal/model"
)

// ---- 文章（后台）----

// AllArticles 返回所有文章（含草稿），后台列表用。
func (s *Store) AllArticles() []model.Article {
	var arts []model.Article
	s.db.Order("created_at desc").Find(&arts)
	return arts
}

func (s *Store) ArticleByID(id uint) (model.Article, error) {
	var a model.Article
	err := s.db.First(&a, id).Error
	return a, err
}

func (s *Store) CreateArticle(a *model.Article) error { return s.db.Create(a).Error }

func (s *Store) UpdateArticle(a *model.Article) error { return s.db.Save(a).Error }

// DeleteArticle 删除文章及其分类/标签关联与评论。
func (s *Store) DeleteArticle(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("cid = ?", id).Delete(&model.Relationship{}).Error; err != nil {
			return err
		}
		if err := tx.Where("article_id = ?", id).Delete(&model.Comment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Article{}, id).Error
	})
}

// SlugExists 判断 slug 是否已被其他文章占用（excludeID=0 表示新建）。
func (s *Store) SlugExists(slug string, excludeID uint) bool {
	var n int64
	q := s.db.Model(&model.Article{}).Where("slug = ?", slug)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	q.Count(&n)
	return n > 0
}

// SetArticleMetas 用给定分类/标签 ID 重建文章关联（先删后建）。
func (s *Store) SetArticleMetas(cid uint, mids []uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("cid = ?", cid).Delete(&model.Relationship{}).Error; err != nil {
			return err
		}
		for _, mid := range mids {
			if err := tx.Create(&model.Relationship{Cid: cid, Mid: mid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// MetaIDsOfArticle 返回文章已关联的分类/标签 ID。
func (s *Store) MetaIDsOfArticle(cid uint) []uint {
	var rels []model.Relationship
	s.db.Where("cid = ?", cid).Find(&rels)
	ids := make([]uint, 0, len(rels))
	for _, r := range rels {
		ids = append(ids, r.Mid)
	}
	return ids
}

// ---- 分类/标签（后台）----

func (s *Store) MetaByID(id uint) (model.Meta, error) {
	var m model.Meta
	err := s.db.First(&m, id).Error
	return m, err
}

func (s *Store) CreateMeta(m *model.Meta) error { return s.db.Create(m).Error }
func (s *Store) UpdateMeta(m *model.Meta) error { return s.db.Save(m).Error }

// DeleteMeta 删除分类/标签及其全部关联。
func (s *Store) DeleteMeta(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("mid = ?", id).Delete(&model.Relationship{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Meta{}, id).Error
	})
}

// MetaSlugExists 判断某类型下 slug 是否被占用。
func (s *Store) MetaSlugExists(typ, slug string, excludeID uint) bool {
	var n int64
	q := s.db.Model(&model.Meta{}).Where("type = ? AND slug = ?", typ, slug)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	q.Count(&n)
	return n > 0
}

// ---- 评论（后台）----

func (s *Store) AllComments() []model.Comment {
	var list []model.Comment
	s.db.Order("created_at desc").Find(&list)
	return list
}

func (s *Store) CommentByID(id uint) (model.Comment, error) {
	var cm model.Comment
	err := s.db.First(&cm, id).Error
	return cm, err
}

func (s *Store) UpdateCommentStatus(id uint, status string) error {
	return s.db.Model(&model.Comment{}).Where("id = ?", id).Update("status", status).Error
}

func (s *Store) DeleteComment(id uint) error {
	return s.db.Delete(&model.Comment{}, id).Error
}
