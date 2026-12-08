package view

import "html/template"

// ArticleView 是给模板用的文章视图
type ArticleView struct {
	ID          uint
	Slug        string
	Title       string
	Category    string // 首个分类名（列表展示用）
	Categories  []MetaView
	Tags        []MetaView
	Emoji       string
	Excerpt     string
	Date        string
	ContentType string
	ContentHTML template.HTML
	CommentsNum int
	Comments    []CommentView
}

// MetaView 是分类/标签视图
type MetaView struct {
	Name string
	Slug string
	Type string
}

// CommentView 是给模板用的评论视图
type CommentView struct {
	Author  string
	Content string
	Date    string
	Initial string
}

// Project 是作品条目
type Project struct {
	Name, Mark, Description string
	Tags                    []string
}

// SiteLink 是友情链接条目
type SiteLink struct {
	Name, Href, Mark, Domain, Description string
}

// Message 是留言板条目
type Message struct {
	Name, Time, Text string
}
