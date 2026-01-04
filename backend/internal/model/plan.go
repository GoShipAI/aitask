package model

import (
	"time"
)

type Plan struct {
	ID          uint       `gorm:"primarykey" json:"id"`
	UserID      uint       `gorm:"not null;index" json:"userId"`
	AgentID     uint       `gorm:"not null" json:"agentId"`
	Description string     `gorm:"type:text" json:"description"`
	Status      string     `gorm:"size:20;default:'active'" json:"status"` // active, completed, cancelled
	CompletedAt *time.Time `json:"completedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`

	User       User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Agent      Agent      `gorm:"foreignKey:AgentID" json:"agent,omitempty"`
	Tasks      []Task     `gorm:"foreignKey:PlanID" json:"tasks,omitempty"`
	PlanReport PlanReport `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:PlanID;references:ID" json:"planReport,omitempty"`
}

func (Plan) TableName() string {
	return "plans"
}
