package db

import (
	"time"

	"typun/internal/model"
)

// 演示数据（原 db.go 的 seed 内容原样迁出，便于 db.go 保持精简）。

func seedArticleList() []model.Article {
	return []model.Article{
		{
			Title: "你好，世界：博客的第一篇文章", Slug: "hello-world",
			ContentType: "markdown", Emoji: "👋", Excerpt: "万事开头难，这是开头的开头。",
			CreatedAt: time.Date(2026, 11, 20, 0, 0, 0, 0, time.Local),
			Content: "# 你好，世界\n\n这是用 **GORM + Gin** 搭起来的第一篇文章，正文以 *markdown* 存储。\n\n" +
				"## 为什么写博客\n\n- 记录经验，方便回看\n- 把想法写清楚，本身就是一种思考\n- 交个朋友\n\n" +
				"## 一个小代码块\n\n~~~go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello, world\")\n}\n~~~\n\n> 莫道桑榆晚，为霞尚满天。\n",
		},
		{
			Title: "二叉树的四种遍历方式", Slug: "binary-tree-traversal",
			ContentType: "markdown", Emoji: "🌳", Excerpt: "前序、中序、后序与层序，一次讲清楚。",
			CreatedAt: time.Date(2026, 11, 8, 0, 0, 0, 0, time.Local),
			Content:   "## 四种遍历\n\n| 方式 | 顺序 |\n| --- | --- |\n| 前序 | 根-左-右 |\n| 中序 | 左-根-右 |\n| 后序 | 左-右-根 |\n| 层序 | 逐层从左到右 |\n\n~~~go\nfunc inorder(n *Node, visit func(*Node)) {\n\tif n == nil { return }\n\tinorder(n.Left, visit)\n\tvisit(n)\n\tinorder(n.Right, visit)\n}\n~~~\n\n递归写法最直观，迭代写法更省栈。\n",
		},
		{
			Title: "Soak 主题设计手记", Slug: "soak-theme",
			ContentType: "markdown", Emoji: "🪷", Excerpt: "关于纸质感配色与排版的一次尝试。",
			CreatedAt: time.Date(2026, 10, 26, 0, 0, 0, 0, time.Local),
			Content:   "## 纸质感\n\n低饱和、暖色调、细边框，尽量让文字成为主角。\n\n- 背景用米白，而不是纯白\n- 分割线要浅\n- 阴影要克制\n\n## 字体\n\n优先 MiSans，中文和拉丁共用一套，观感更统一。\n",
		},
		{
			Title: "半生沉潜皆书卷 —— 我的硕士毕业论文致谢", Slug: "thesis-acknowledgments",
			ContentType: "markdown", Emoji: "🎓", Excerpt: "黄粱一梦二十载。",
			CreatedAt: time.Date(2026, 5, 19, 0, 0, 0, 0, time.Local),
			Content:   "## 致谢\n\n黄粱一梦二十载。感谢一路同行的师长、同学和家人。\n\n> 莫道桑榆晚，为霞尚满天。\n",
		},
		{
			Title: "南京师范大学 2023 教育信工考研初复试经验分享", Slug: "nnu-2023-experience",
			ContentType: "markdown", Emoji: "😣", Excerpt: "从专科到硕士研究生的逆袭之路。",
			CreatedAt: time.Date(2023, 6, 7, 0, 0, 0, 0, time.Local),
			Content:   "## 初试\n\n把真题当教材，反复做三遍。\n\n## 复试\n\n诚实、稳定、不要慌。\n",
		},
		{
			Title: "用 HTML 直接排版的一篇文章", Slug: "html-post-demo",
			ContentType: "html", Emoji: "🧩", Excerpt: "演示 content_type = html 的文章：正文按原样渲染。",
			CreatedAt: time.Date(2026, 11, 25, 0, 0, 0, 0, time.Local),
			Content: "<h2>这是一篇 HTML 文章</h2>\n<p>本页的 <code>content_type</code> 是 <strong>html</strong>，正文不再经过 markdown 解析，而是直接渲染。</p>\n" +
				"<blockquote><p>适合迁移历史 HTML 内容，或需要复杂结构的页面。</p></blockquote>\n" +
				"<p>普通 markdown 文章则存 <code>content_type = markdown</code>。</p>\n",
		},
	}
}

func seedCommentList(articles []model.Article) []model.Comment {
	return []model.Comment{
		{ArticleID: articles[0].ID, Author: "路人甲", Mail: "a@example.com", Content: "博客很好看，配色很舒服！", CreatedAt: time.Date(2026, 11, 21, 10, 0, 0, 0, time.Local)},
		{ArticleID: articles[0].ID, Author: "Veen", Mail: "veen@example.com", Content: "谢谢，欢迎常来～", CreatedAt: time.Date(2026, 11, 21, 12, 0, 0, 0, time.Local)},
		{ArticleID: articles[1].ID, Author: "同学", Content: "层序遍历用队列写会更顺。", CreatedAt: time.Date(2026, 11, 9, 9, 0, 0, 0, time.Local)},
	}
}

type metaDef struct {
	Name, Slug, Type, Desc string
	Slugs                  []string
}

var seedMetaDefs = []metaDef{
	// 分类
	{"随笔", "essay", "category", "随手写写", []string{"hello-world"}},
	{"算法", "algorithm", "category", "算法与数据结构", []string{"binary-tree-traversal"}},
	{"设计", "design", "category", "界面与设计", []string{"soak-theme"}},
	{"生活拾光", "life", "category", "生活记录", []string{"thesis-acknowledgments"}},
	{"经验分享", "experience", "category", "经验与总结", []string{"nnu-2023-experience"}},
	{"演示", "demo", "category", "功能演示", []string{"html-post-demo"}},
	// 标签
	{"GORM", "gorm", "tag", "", []string{"hello-world"}},
	{"Gin", "gin", "tag", "", []string{"hello-world"}},
	{"Markdown", "markdown", "tag", "", []string{"hello-world", "html-post-demo"}},
	{"Go", "go", "tag", "", []string{"binary-tree-traversal"}},
	{"算法题", "algo", "tag", "", []string{"binary-tree-traversal"}},
	{"CSS", "css", "tag", "", []string{"soak-theme"}},
	{"UI", "ui", "tag", "", []string{"soak-theme"}},
	{"生活", "daily", "tag", "", []string{"thesis-acknowledgments", "nnu-2023-experience"}},
	{"考研", "kaoyan", "tag", "", []string{"nnu-2023-experience"}},
	{"HTML", "html", "tag", "", []string{"html-post-demo"}},
}
