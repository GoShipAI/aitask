package model

import "time"

// LLMCallLog LLM 调用记录
type LLMCallLog struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"userId"`
	PlanID    *uint     `gorm:"index" json:"planId"`
	Provider  string    `gorm:"size:50;not null" json:"provider"` // openai, gemini, bailian, doubao
	Model     string    `gorm:"size:100" json:"model"`
	Purpose   string    `gorm:"size:50" json:"purpose"`       // generate_tasks, generate_report
	Prompt    string    `gorm:"type:text" json:"prompt"`      // 发送的提示词
	Response  string    `gorm:"type:text" json:"response"`    // LLM 返回的内容
	TokenUsed int       `gorm:"default:0" json:"tokenUsed"`   // 消耗的 token 数量
	Success   bool      `gorm:"default:false" json:"success"` // 是否成功
	Error     string    `gorm:"type:text" json:"error"`       // 错误信息(如果失败)
	Duration  int       `gorm:"default:0" json:"duration"`    // 调用耗时(毫秒)
	CreatedAt time.Time `json:"createdAt"`
}

func (LLMCallLog) TableName() string {
	return "llm_call_logs"
}
