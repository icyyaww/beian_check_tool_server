package handler

import (
	"beian_check_tool_server/internal/middleware"
	"beian_check_tool_server/internal/service"
	"beian_check_tool_server/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

// Register 用户注册
func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	user, err := h.userService.Register(req.Username, req.Password, req.Nickname, req.Email, req.Phone)
	if err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, user.ToResponse())
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Type     string `json:"type"` // account
}

// LoginResponse 登录响应
type LoginResponse struct {
	Status           string `json:"status"`
	Type             string `json:"type"`
	CurrentAuthority string `json:"currentAuthority"`
	Token            string `json:"token"`
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	token, user, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		// 直接返回 Ant Design Pro 期望的格式，不使用统一响应包装
		c.JSON(200, LoginResponse{
			Status:           "error",
			Type:             req.Type,
			CurrentAuthority: "guest",
		})
		return
	}

	// 直接返回 Ant Design Pro 期望的格式，不使用统一响应包装
	c.JSON(200, LoginResponse{
		Status:           "ok",
		Type:             req.Type,
		CurrentAuthority: user.Role,
		Token:            token,
	})
}

// Logout 退出登录
func (h *UserHandler) Logout(c *gin.Context) {
	response.Success(c, gin.H{})
}

// GetCurrentUser 获取当前用户
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserID)
	if userID == 0 {
		response.Unauthorized(c, "未登录")
		return
	}

	user, err := h.userService.GetCurrentUser(userID)
	if err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, user.ToResponse())
}

// GetUserList 获取用户列表
func (h *UserHandler) GetUserList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	username := c.Query("username")
	role := c.Query("role")

	var status *int
	if s := c.Query("status"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			status = &v
		}
	}

	users, total, err := h.userService.GetUserList(page, pageSize, username, role, status)
	if err != nil {
		response.Error(c, "500", "获取用户列表失败")
		return
	}

	// 转换为响应格式
	var userResponses []interface{}
	for _, u := range users {
		userResponses = append(userResponses, u.ToResponse())
	}

	response.SuccessWithTotal(c, userResponses, total)
}

// GetUser 获取单个用户
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, "400", "无效的用户 ID")
		return
	}

	user, err := h.userService.GetUserByID(uint(id))
	if err != nil {
		response.Error(c, "404", "用户不存在")
		return
	}

	response.Success(c, user.ToResponse())
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role" binding:"required"`
	Status   int    `json:"status"`
}

// CreateUser 创建用户
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	user, err := h.userService.CreateUser(req.Username, req.Password, req.Nickname, req.Email, req.Phone, req.Role, req.Status)
	if err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, user.ToResponse())
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Status   int    `json:"status"`
}

// UpdateUser 更新用户
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, "400", "无效的用户 ID")
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	user, err := h.userService.UpdateUser(uint(id), req.Nickname, req.Email, req.Phone, req.Role, req.Status)
	if err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, user.ToResponse())
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, "400", "无效的用户 ID")
		return
	}

	if err := h.userService.DeleteUser(uint(id)); err != nil {
		response.Error(c, "500", "删除用户失败")
		return
	}

	response.Success(c, gin.H{"message": "删除成功"})
}

// UpdatePasswordRequest 更新密码请求
type UpdatePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

// UpdatePassword 更新密码
func (h *UserHandler) UpdatePassword(c *gin.Context) {
	userID := c.GetUint(middleware.ContextUserID)

	var req UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	if err := h.userService.UpdatePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, gin.H{"message": "密码修改成功"})
}

// ResetPasswordRequest 重置密码请求
type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required,min=6"`
}

// ResetPassword 重置密码（管理员）
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, "400", "无效的用户 ID")
		return
	}

	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	if err := h.userService.ResetPassword(uint(id), req.Password); err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, gin.H{"message": "密码重置成功"})
}
