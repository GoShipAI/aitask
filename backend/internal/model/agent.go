package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// FormFieldOption 表单字段选项（用于 select 类型）
type FormFieldOption struct {
	Label string `json:"label"` // 显示文本
	Value string `json:"value"` // 实际值
}

// FormField 表单字段定义
type FormField struct {
	Name        string            `json:"name"`                  // 变量名，对应模板中的 {{ .name }}
	Label       string            `json:"label"`                 // 显示标签
	Type        string            `json:"type"`                  // 类型: input/select/date/number/textarea
	Required    bool              `json:"required"`              // 是否必填
	Placeholder string            `json:"placeholder,omitempty"` // 占位符
	Options     []FormFieldOption `json:"options,omitempty"`     // select 类型的选项
	DefaultValue string           `json:"defaultValue,omitempty"` // 默认值，date 类型可用 "today"
	Min         *float64          `json:"min,omitempty"`         // number 类型最小值
	Max         *float64          `json:"max,omitempty"`         // number 类型最大值
	Unit        string            `json:"unit,omitempty"`        // 单位（如 cm, kg）
}

// FormFields 表单字段列表，实现 GORM 的 Scanner 和 Valuer 接口
type FormFields []FormField

// Scan 从数据库读取 JSON
func (f *FormFields) Scan(value interface{}) error {
	if value == nil {
		*f = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, f)
}

// Value 写入数据库为 JSON
func (f FormFields) Value() (driver.Value, error) {
	if f == nil {
		return nil, nil
	}
	return json.Marshal(f)
}

type Agent struct {
	ID          uint       `gorm:"primarykey" json:"id"`
	Name        string     `gorm:"size:100;not null" json:"name"`
	Description string     `gorm:"size:500" json:"description"`
	Prompt      string     `gorm:"type:text" json:"prompt"`
	FormFields  FormFields `gorm:"type:json" json:"formFields"`   // 表单字段定义
	Model       string     `gorm:"size:50;not null" json:"model"` // openai, gemini, bailian, doubao
	ModelName   string     `gorm:"size:100" json:"modelName"`     // gpt-4, gemini-pro, etc.
	UsageCount  int        `gorm:"default:0" json:"usageCount"`   // 使用次数
	IsActive    bool       `gorm:"default:true" json:"isActive"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func (Agent) TableName() string {
	return "agents"
}
