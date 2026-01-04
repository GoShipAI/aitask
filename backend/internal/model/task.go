package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// TaskStep 任务步骤
type TaskStep struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// TaskSteps 任务步骤列表，用于 GORM JSON 序列化
type TaskSteps []TaskStep

func (s TaskSteps) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

func (s *TaskSteps) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, s)
}

type Task struct {
	ID          uint       `gorm:"primarykey" json:"id"`
	PlanID      uint       `gorm:"not null;index" json:"planId"`
	UserID      uint       `gorm:"not null;index" json:"userId"`
	Type        string     `gorm:"size:50;index" json:"type"` // 任务类型，如：运动、饮食、学习等
	Title       string     `gorm:"size:200;not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	Steps       TaskSteps  `gorm:"type:json" json:"steps,omitempty"`        // 任务步骤
	ExecuteAt   string     `gorm:"size:20" json:"executeAt,omitempty"`      // 执行时间，如 "19:30"
	Status      string     `gorm:"size:20;default:'pending'" json:"status"` // pending, in_progress, completed, cancelled
	ScheduledAt time.Time  `gorm:"index" json:"scheduledAt"`                // 计划执行日期
	CompletedAt *time.Time `json:"completedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`

	Plan Plan `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Task) TableName() string {
	return "tasks"
}
