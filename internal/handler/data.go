package handler

import "typun/internal/view"

// 站点静态展示数据（作品 / 好站 / 留言初始值）。P0 保持原样硬编码，
// 后续 P2 后台 / P0-2 Options 再迁入数据库。

var Projects = []view.Project{
	{Name: "typun", Mark: "ty", Tags: []string{"Go", "Gin", "GORM"}, Description: "本项目：Go + Gin + GORM 驱动的博客后端。"},
	{Name: "Soak Theme", Mark: "so", Tags: []string{"CSS", "UI"}, Description: "一套纸质感、低饱和的界面主题。"},
}

var Sites = []view.SiteLink{
	{Name: "Cali Castle", Href: "https://cali.so/", Mark: "C", Domain: "cali.so", Description: "Design engineer，关注设计、开发与生活方式。"},
	{Name: "Anthony Fu", Href: "https://antfu.me/", Mark: "A", Domain: "antfu.me", Description: "开源开发者，Vue、Vite 与 Nuxt 生态的核心贡献者。"},
	{Name: "DIYgod", Href: "https://diygod.cc/", Mark: "D", Domain: "diygod.cc", Description: "独立开发者，RSSHub、DPlayer 等项目的作者。"},
	{Name: "阮一峰的网络日志", Href: "https://www.ruanyifeng.com/blog/", Mark: "阮", Domain: "ruanyifeng.com", Description: "科技爱好者周刊，以及持续了很多年的技术写作。"},
}

var InitialMessages = []view.Message{
	{Name: "路人甲", Time: "2026.11.28", Text: "博客很好看，配色很舒服！"},
	{Name: "Veen", Time: "2026.11.28", Text: "谢谢，欢迎常来～"},
}
