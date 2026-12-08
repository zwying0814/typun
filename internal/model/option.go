package model

// Option 是站点级键值配置（仿 Typecho 的 options 表）。
// 后台设置页、主题选项、插件配置最终都落在这张表，通过 type 区分归属。
type Option struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"size:191;uniqueIndex;not null"` // 键，如 site.title
	Value string `gorm:"type:text"`                     // 值，统一存字符串（复杂类型由调用方 JSON 编解码）
	Type  string `gorm:"size:20;index;default:site"`    // site / theme / plugin
}
