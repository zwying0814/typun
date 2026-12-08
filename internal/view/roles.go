package view

import "typun/internal/model"

// RoleOption 是角色下拉选项。
type RoleOption struct {
	Value, Label string
}

// RoleOptions 返回可选角色（用于后台表单下拉）。
func RoleOptions() []RoleOption {
	return []RoleOption{
		{model.RoleAdmin, "管理员"},
		{model.RoleEditor, "编辑"},
		{model.RoleContributor, "投稿者"},
		{model.RoleVisitor, "访客"},
	}
}
