package model

import (
	"time"

	"gorm.io/gorm"
)

// 用户角色常量
const (
	RoleAdmin   = "admin"   // 超级管理员
	RoleManager = "manager" // 普通管理员
	RoleUser    = "user"    // 普通用户
)

// 用户状态常量
const (
	StatusActive   = 1 // 正常
	StatusDisabled = 0 // 禁用
)

// User 用户模型
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Username  string         `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password  string         `gorm:"size:100;not null" json:"-"`
	Nickname  string         `gorm:"size:50" json:"nickname"`
	Email     string         `gorm:"size:100" json:"email"`
	Phone     string         `gorm:"size:20" json:"phone"`
	Avatar    string         `gorm:"size:255" json:"avatar"`
	Role      string         `gorm:"size:20;default:user" json:"role"`
	Status    int            `gorm:"default:1" json:"status"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}

// UserResponse 用户响应（用于 Ant Design Pro currentUser）
type UserResponse struct {
	ID       uint   `json:"userid"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Access   string `json:"access"`
	Status   int    `json:"status"`
	Username string `json:"username"`
}

// ToResponse 转换为响应格式
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:       u.ID,
		Name:     u.Nickname,
		Avatar:   u.Avatar,
		Email:    u.Email,
		Phone:    u.Phone,
		Access:   u.Role,
		Status:   u.Status,
		Username: u.Username,
	}
}
