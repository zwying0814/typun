package service

import (
	"typun/internal/model"
	"typun/internal/repo"
	"typun/internal/view"
)

// Content 提供"模型 → 视图"的组装服务。
type Content struct {
	store *repo.Store
}

func NewContent(store *repo.Store) *Content { return &Content{store: store} }

// BuildViews 批量把文章模型组装为视图（含分类/标签）。
func (s *Content) BuildViews(list []model.Article) []view.ArticleView {
	ids := make([]uint, 0, len(list))
	for _, a := range list {
		ids = append(ids, a.ID)
	}
	metaMap := s.store.MetaMapByArticleIDs(ids)
	views := make([]view.ArticleView, 0, len(list))
	for _, a := range list {
		v := view.BuildArticleView(a)
		view.ApplyMetas(&v, metaMap[a.ID])
		views = append(views, v)
	}
	return views
}

// BuildDetail 组装单篇文章详情（含评论）。
func (s *Content) BuildDetail(a model.Article) view.ArticleView {
	v := view.BuildArticleView(a)
	view.ApplyMetas(&v, s.store.MetaMapByArticleIDs([]uint{a.ID})[a.ID])
	comments := s.store.ApprovedComments(a.ID)
	v.Comments = view.BuildCommentViews(comments)
	v.CommentsNum = len(comments)
	return v
}

// ViewBySlug 按 slug 取文章视图（含分类/标签，不含评论）。
func (s *Content) ViewBySlug(slug string) (view.ArticleView, error) {
	a, err := s.store.PublishedBySlug(slug)
	if err != nil {
		return view.ArticleView{}, err
	}
	v := view.BuildArticleView(a)
	view.ApplyMetas(&v, s.store.MetaMapByArticleIDs([]uint{a.ID})[a.ID])
	return v, nil
}
