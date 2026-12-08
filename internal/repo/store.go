package repo

import (
	"gorm.io/gorm"

	"typun/internal/model"
)

// Store 封装数据访问。P0 阶段以 *gorm.DB 为底层，所有查询集中于此，
// 便于后续替换/测试与接入 Hook。
type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store { return &Store{db: db} }

// ---- 文章 ----

func (s *Store) RecentPublished(limit int) []model.Article {
	var arts []model.Article
	s.db.Where("status = ?", "publish").Order("created_at desc").Limit(limit).Find(&arts)
	return arts
}

func (s *Store) AllPublished() []model.Article {
	var arts []model.Article
	s.db.Where("status = ?", "publish").Order("created_at desc").Find(&arts)
	return arts
}

func (s *Store) PublishedBySlug(slug string) (model.Article, error) {
	var a model.Article
	err := s.db.Where("slug = ? AND status = ?", slug, "publish").First(&a).Error
	return a, err
}

func (s *Store) AnyBySlug(slug string) (model.Article, error) {
	var a model.Article
	err := s.db.Where("slug = ?", slug).First(&a).Error
	return a, err
}

func (s *Store) PublishedByIDs(ids []uint) []model.Article {
	if len(ids) == 0 {
		return nil
	}
	var arts []model.Article
	s.db.Where("id IN ? AND status = ?", ids, "publish").Order("created_at desc").Find(&arts)
	return arts
}

// ---- 分类/标签 ----

func (s *Store) MetasByType(typ string) []model.Meta {
	var list []model.Meta
	s.db.Where("type = ?", typ).Order("id asc").Find(&list)
	return list
}

func (s *Store) MetaBySlug(typ, slug string) (model.Meta, error) {
	var m model.Meta
	err := s.db.Where("type = ? AND slug = ?", typ, slug).First(&m).Error
	return m, err
}

// MetaMapByArticleIDs 批量加载文章的分类/标签（仿 Typecho relationships）。
func (s *Store) MetaMapByArticleIDs(ids []uint) map[uint][]model.Meta {
	res := make(map[uint][]model.Meta)
	if len(ids) == 0 {
		return res
	}
	var rels []model.Relationship
	s.db.Where("cid IN ?", ids).Find(&rels)
	if len(rels) == 0 {
		return res
	}
	midSet := map[uint]bool{}
	for _, r := range rels {
		midSet[r.Mid] = true
	}
	mids := make([]uint, 0, len(midSet))
	for id := range midSet {
		mids = append(mids, id)
	}
	var metas []model.Meta
	s.db.Where("id IN ?", mids).Find(&metas)
	byID := map[uint]model.Meta{}
	for _, m := range metas {
		byID[m.ID] = m
	}
	for _, r := range rels {
		if m, ok := byID[r.Mid]; ok {
			res[r.Cid] = append(res[r.Cid], m)
		}
	}
	return res
}

// ArticleIDsByMid 返回某分类/标签下的文章 ID。
func (s *Store) ArticleIDsByMid(mid uint) []uint {
	var rels []model.Relationship
	s.db.Where("mid = ?", mid).Find(&rels)
	ids := make([]uint, 0, len(rels))
	for _, r := range rels {
		ids = append(ids, r.Cid)
	}
	return ids
}

// ---- 评论 ----

func (s *Store) ApprovedComments(articleID uint) []model.Comment {
	var comments []model.Comment
	s.db.Where("article_id = ? AND status = ?", articleID, "approved").Order("created_at asc").Find(&comments)
	return comments
}

func (s *Store) CreateComment(cm *model.Comment) error {
	return s.db.Create(cm).Error
}

func (s *Store) CountApprovedComments(articleID uint) int64 {
	var count int64
	s.db.Model(&model.Comment{}).Where("article_id = ? AND status = ?", articleID, "approved").Count(&count)
	return count
}

func (s *Store) UpdateArticleCommentNum(articleID uint, n int64) {
	s.db.Model(&model.Article{}).Where("id = ?", articleID).Update("comments_num", n)
}
