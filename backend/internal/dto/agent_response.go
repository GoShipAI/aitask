package dto

// AgentTaskResponse 通用任务生成响应结构
type AgentTaskResponse struct {
	PlanTitle  string      `json:"planTitle"`
	DailyPlans []DailyPlan `json:"dailyPlans"`
}

// DailyPlan 每日计划结构
type DailyPlan struct {
	Day   int         `json:"day"`
	Date  string      `json:"date"`
	Tasks []AgentTask `json:"tasks"`
}

// TaskStep 任务步骤结构
type TaskStep struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AgentTask 任务结构
type AgentTask struct {
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ExecuteAt   string     `json:"executeAt,omitempty"`
	Steps       []TaskStep `json:"steps,omitempty"`
}
