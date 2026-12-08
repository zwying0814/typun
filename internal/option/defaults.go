package option

// SiteDefaults 是站点级默认配置。键名统一以 site. 前缀。
// 已存在的值不会被覆盖（见 SeedDefaults）。
var SiteDefaults = map[string]string{
	"site.title":        "阿卷的博客",            // <title> 与站点标题
	"site.brand":        "阿卷",               // 页头品牌名
	"site.brand_sub":    "Veen Blog",        // 页头品牌副标题
	"site.slogan":       "Zwy.Life",         // <title> 后缀
	"site.description":  "大模型善后工程师，技术理想主义。", // 首页/SEO 描述
	"site.footer_text":  "2020–2026 © 赵阿卷",  // 页脚版权
	"site.footer_quote": "莫道桑榆晚，为霞尚满天。",     // 页脚标语
	"site.email":        "hi@example.com",   // 联系邮箱
	"site.github":       "https://github.com/zwying0814",
	"site.per_page":     "10", // 列表每页条数（供 P6 分页用）
}

// SiteInfo 是模板可直接使用的站点信息聚合（由 Options 派生，避免模板多次调用 Get）。
type SiteInfo struct {
	Title       string
	Brand       string
	BrandSub    string
	Slogan      string
	Description string
	FooterText  string
	FooterQuote string
	Email       string
	GitHub      string
	PerPage     int
}

// SiteInfo 从 Options 汇总出 SiteInfo（缺省值兜底）。
func (o *Options) SiteInfo() SiteInfo {
	return SiteInfo{
		Title:       o.GetDefault("site.title", SiteDefaults["site.title"]),
		Brand:       o.GetDefault("site.brand", SiteDefaults["site.brand"]),
		BrandSub:    o.GetDefault("site.brand_sub", SiteDefaults["site.brand_sub"]),
		Slogan:      o.GetDefault("site.slogan", SiteDefaults["site.slogan"]),
		Description: o.GetDefault("site.description", SiteDefaults["site.description"]),
		FooterText:  o.GetDefault("site.footer_text", SiteDefaults["site.footer_text"]),
		FooterQuote: o.GetDefault("site.footer_quote", SiteDefaults["site.footer_quote"]),
		Email:       o.GetDefault("site.email", SiteDefaults["site.email"]),
		GitHub:      o.GetDefault("site.github", SiteDefaults["site.github"]),
		PerPage:     atoiDefault(o.GetDefault("site.per_page", SiteDefaults["site.per_page"]), 10),
	}
}

func atoiDefault(s string, def int) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return def
		}
		n = n*10 + int(r-'0')
	}
	if n == 0 {
		return def
	}
	return n
}
