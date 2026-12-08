package view

import (
	"html/template"
	"strings"
	"testing"

	"typun/internal/model"
)

func TestBuildArticleViewMarkdown(t *testing.T) {
	v := BuildArticleView(model.Article{
		Slug: "x", Title: "标题", ContentType: "markdown", Content: "# hi\n\n**bold**",
	})
	if !strings.Contains(string(v.ContentHTML), "<h1") {
		t.Fatalf("markdown not rendered: %s", v.ContentHTML)
	}
}

func TestBuildArticleViewHTMLPassthrough(t *testing.T) {
	v := BuildArticleView(model.Article{ContentType: "html", Content: "<h2>raw</h2>"})
	if string(v.ContentHTML) != "<h2>raw</h2>" {
		t.Fatalf("html passthrough wrong: %s", v.ContentHTML)
	}
}

func TestApplyMetasAndMatch(t *testing.T) {
	v := ArticleView{Title: "Go 教程"}
	ApplyMetas(&v, []model.Meta{
		{Name: "算法", Slug: "algorithm", Type: "category"},
		{Name: "Go", Slug: "go", Type: "tag"},
	})
	if v.Category != "算法" {
		t.Fatalf("first category want 算法 got %s", v.Category)
	}
	if !v.HasCategory("algorithm") {
		t.Fatal("HasCategory algorithm false")
	}
	if !v.HasQuery("go") {
		t.Fatal("HasQuery go should hit title/tag")
	}
	if v.HasQuery("python") {
		t.Fatal("HasQuery python should miss")
	}
	if !Match(v, "algorithm", "go") {
		t.Fatal("Match should be true")
	}
	if Match(v, "design", "") {
		t.Fatal("Match design should be false")
	}
}

func TestCountMatching(t *testing.T) {
	views := []ArticleView{{Title: "a", Category: ""}, {Title: "b"}}
	if n := CountMatching(views, "", ""); n != 2 {
		t.Fatalf("want 2 got %d", n)
	}
	_ = template.HTML("") // 保持 import
}
