package model

import (
	"time"

	"gorm.io/gorm"
)

// 存活结果常量
const (
	AliveResultAlive = 1 // 存活
	AliveResultDead  = 0 // 死亡
)

// AliveRule 存活规则模型
type AliveRule struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	StatusCode  string         `gorm:"size:50" json:"statusCode"`  // 状态码，如 200, 301, 404 等，支持多个用逗号分隔
	Field       string         `gorm:"size:100" json:"field"`      // 匹配字段，如 body, header, title 等
	Regex       string         `gorm:"size:500" json:"regex"`      // 正则表达式
	AliveResult int            `gorm:"default:1" json:"aliveResult"` // 存活结果：1-存活，0-死亡
	Description string         `gorm:"size:500" json:"description"`  // 描述
	Status      int            `gorm:"default:1" json:"status"`      // 状态：1-启用，0-禁用
	Priority    int            `gorm:"default:0" json:"priority"`    // 优先级，数字越大优先级越高
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (AliveRule) TableName() string {
	return "alive_rules"
}

// AliveRuleResponse 存活规则响应
type AliveRuleResponse struct {
	ID          uint   `json:"id"`
	StatusCode  string `json:"statusCode"`
	Field       string `json:"field"`
	Regex       string `json:"regex"`
	AliveResult int    `json:"aliveResult"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	Priority    int    `json:"priority"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// ToResponse 转换为响应格式
func (r *AliveRule) ToResponse() *AliveRuleResponse {
	return &AliveRuleResponse{
		ID:          r.ID,
		StatusCode:  r.StatusCode,
		Field:       r.Field,
		Regex:       r.Regex,
		AliveResult: r.AliveResult,
		Description: r.Description,
		Status:      r.Status,
		Priority:    r.Priority,
		CreatedAt:   r.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   r.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
