package dto

// CreatePlanRequest 创建计划请求
type CreatePlanRequest struct {
	AgentID     uint              `json:"agentId" binding:"required"`
	Description string            `json:"description" binding:"required"`
	ChatRecords []string          `json:"chatRecords" binding:"omitempty"`
	FormData    map[string]string `json:"formData" binding:"omitempty"` // 表单数据，key 为字段名，value 为用户填写的值
}
