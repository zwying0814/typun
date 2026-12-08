package view

import (
	"bytes"
	stdhtml "html"
	"html/template"
	"strings"

	"github.com/yuin/goldmark"

	"typun/internal/model"
)

var goldmarkMD = goldmark.New()

// BuildArticleView 把 model.Article 转为模板视图（不含分类/标签，由调用方补）。
func BuildArticleView(a model.Article) ArticleView {
	v := ArticleView{
		ID: a.ID, Slug: a.Slug, Title: a.Title,
		Emoji: a.Emoji, Excerpt: a.Excerpt, ContentType: a.ContentType,
		Date: a.CreatedAt.Format("2006.01.02"), CommentsNum: a.CommentsNum,
	}
	switch strings.ToLower(a.ContentType) {
	case "html":
		v.ContentHTML = template.HTML(a.Content)
	default: // markdown
		var buf bytes.Buffer
		if err := goldmarkMD.Convert([]byte(a.Content), &buf); err != nil {
			v.ContentHTML = template.HTML(stdhtml.EscapeString(a.Content))
		} else {
			v.ContentHTML = template.HTML(buf.String())
		}
	}
	return v
}

// ApplyMetas 把分类/标签元组应用到视图。
func ApplyMetas(v *ArticleView, metas []model.Meta) {
	for _, m := range metas {
		mv := MetaView{Name: m.Name, Slug: m.Slug, Type: m.Type}
		switch m.Type {
		case "category":
			v.Categories = append(v.Categories, mv)
			if v.Category == "" {
				v.Category = m.Name
			}
		case "tag":
			v.Tags = append(v.Tags, mv)
		}
	}
}

// BuildCommentViews 把评论模型转为视图。
func BuildCommentViews(list []model.Comment) []CommentView {
	views := make([]CommentView, 0, len(list))
	for _, cm := range list {
		initial := "匿"
		if r := []rune(strings.TrimSpace(cm.Author)); len(r) > 0 {
			initial = string(r[0])
		}
		views = append(views, CommentView{
			Author: cm.Author, Content: cm.Content,
			Date: cm.CreatedAt.Format("2006.01.02 15:04"), Initial: initial,
		})
	}
	return views
}

// HasCategory 供模板判断文章是否属于某个分类（用于分类页初始隐藏）
func (v ArticleView) HasCategory(slug string) bool {
	for _, m := range v.Categories {
		if m.Slug == slug {
			return true
		}
	}
	return false
}

// HasQuery 供搜索过滤（标题 / 摘要 / 分类名 / 标签名，忽略大小写）
func (v ArticleView) HasQuery(q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}
	parts := []string{v.Title, v.Excerpt, v.Category}
	for _, m := range v.Categories {
		parts = append(parts, m.Name)
	}
	for _, m := range v.Tags {
		parts = append(parts, m.Name)
	}
	for _, p := range parts {
		if strings.Contains(strings.ToLower(p), q) {
			return true
		}
	}
	return false
}

// Match 判断视图是否匹配分类与搜索条件。
func Match(v ArticleView, cat, q string) bool {
	if cat != "" && !v.HasCategory(cat) {
		return false
	}
	if q != "" && !v.HasQuery(q) {
		return false
	}
	return true
}

// CountMatching 统计满足条件的视图数量。
func CountMatching(views []ArticleView, cat, q string) int {
	n := 0
	for _, v := range views {
		if Match(v, cat, q) {
			n++
		}
	}
	return n
}
