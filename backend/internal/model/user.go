package model

import (
	"time"
)

type User struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Username  string    `gorm:"uniqueIndex;size:50" json:"username"`         // 用户名
	Password  string    `gorm:"size:100" json:"-"`                           // 密码（不返回给前端）
	OpenID    string    `gorm:"index;size:100" json:"openId"`                // 小程序 openid
	H5OpenID  string    `gorm:"index;size:100" json:"h5OpenId"`              // 公众号 H5 openid
	UnionID   string    `gorm:"index;size:100" json:"unionId"`               // 开放平台 unionid（跨平台统一标识）
	Nickname  string    `gorm:"size:100" json:"nickname"`
	Avatar    string    `gorm:"size:500" json:"avatar"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (User) TableName() string {
	return "users"
}
