package model

import (
	"time"
)

type PlanReport struct {
	ID            uint      `gorm:"primarykey" json:"id"`
	PlanID        uint      `gorm:"not null;index" json:"planId"`
	UserID        uint      `gorm:"not null;index" json:"userId"`
	Content       string    `gorm:"type:text" json:"content"`
	AIAnalysis    string    `gorm:"type:text" json:"aiAnalysis"`
	IndustryStats string    `gorm:"type:text" json:"industryStats"` // 存储为JSON格式
	TokenUsed     int       `gorm:"default:0" json:"tokenUsed"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (PlanReport) TableName() string {
	return "plan_reports"
}
