package dto

import "github.com/xiaobei/aitask/internal/model"

// UpdateTaskStatusRequest 更新任务状态请求
type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending in_progress completed cancelled"`
}

// PlanGroup 计划分组，包含计划信息和该计划下的任务列表
type PlanGroup struct {
	Plan  model.Plan   `json:"plan"`
	Tasks []model.Task `json:"tasks"`
}
