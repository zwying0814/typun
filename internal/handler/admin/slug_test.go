package admin

import (
	"strings"
	"testing"
)

func TestGenSlug(t *testing.T) {
	s := genSlug("Hello World")
	if !strings.HasPrefix(s, "hello-world-") {
		t.Fatalf("genSlug hello world want prefix hello-world-, got %s", s)
	}
	// 纯中文 -> post-时间戳
	c := genSlug("纯中文标题")
	if !strings.HasPrefix(c, "post-") {
		t.Fatalf("genSlug chinese want post- prefix, got %s", c)
	}
}

func TestGenMetaSlug(t *testing.T) {
	if s := genMetaSlug("GoLang"); s != "golang" {
		t.Fatalf("genMetaSlug GoLang want golang got %s", s)
	}
	// 纯中文 -> 稳定哈希，无时间戳
	a := genMetaSlug("技术")
	b := genMetaSlug("技术")
	if a != b {
		t.Fatalf("genMetaSlug should be stable: %s vs %s", a, b)
	}
	if !strings.HasPrefix(a, "m-") {
		t.Fatalf("genMetaSlug chinese want m- prefix, got %s", a)
	}
	if strings.Contains(a, "2026") {
		t.Fatalf("genMetaSlug should not contain timestamp, got %s", a)
	}
}
