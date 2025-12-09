package service

import (
	"beian_check_tool_server/internal/config"
	"beian_check_tool_server/internal/model"
	"beian_check_tool_server/internal/repository"
	"beian_check_tool_server/pkg/jwt"
	"beian_check_tool_server/pkg/utils"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound      = errors.New("用户不存在")
	ErrUserExists        = errors.New("用户名已存在")
	ErrPasswordIncorrect = errors.New("密码错误")
	ErrUserDisabled      = errors.New("用户已被禁用")
)

type UserService struct {
	repo *repository.UserRepository
	jwt  *jwt.JWT
}

func NewUserService() *UserService {
	return &UserService{
		repo: repository.NewUserRepository(),
		jwt:  jwt.NewJWT(config.AppConfig.JWT.Secret, config.AppConfig.JWT.Expire),
	}
}

// Register 用户注册
func (s *UserService) Register(username, password, nickname, email, phone string) (*model.User, error) {
	// 检查用户名是否存在
	if s.repo.ExistsByUsername(username) {
		return nil, ErrUserExists
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: username,
		Password: hashedPassword,
		Nickname: nickname,
		Email:    email,
		Phone:    phone,
		Role:     model.RoleUser,
		Status:   model.StatusActive,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录
func (s *UserService) Login(username, password string) (string, *model.User, error) {
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, ErrUserNotFound
		}
		return "", nil, err
	}

	// 检查用户状态
	if user.Status != model.StatusActive {
		return "", nil, ErrUserDisabled
	}

	// 验证密码
	if !utils.CheckPassword(password, user.Password) {
		return "", nil, ErrPasswordIncorrect
	}

	// 生成 token
	token, err := s.jwt.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

// GetCurrentUser 获取当前用户
func (s *UserService) GetCurrentUser(userID uint) (*model.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// GetUserList 获取用户列表
func (s *UserService) GetUserList(page, pageSize int, username, role string, status *int) ([]model.User, int64, error) {
	return s.repo.List(page, pageSize, username, role, status)
}

// GetUserByID 根据 ID 获取用户
func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	return s.repo.FindByID(id)
}

// CreateUser 创建用户（管理员）
func (s *UserService) CreateUser(username, password, nickname, email, phone, role string, status int) (*model.User, error) {
	if s.repo.ExistsByUsername(username) {
		return nil, ErrUserExists
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: username,
		Password: hashedPassword,
		Nickname: nickname,
		Email:    email,
		Phone:    phone,
		Role:     role,
		Status:   status,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(id uint, nickname, email, phone, role string, status int) (*model.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user.Nickname = nickname
	user.Email = email
	user.Phone = phone
	user.Role = role
	user.Status = status

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// UpdatePassword 更新密码
func (s *UserService) UpdatePassword(id uint, oldPassword, newPassword string) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return ErrUserNotFound
	}

	// 验证旧密码
	if !utils.CheckPassword(oldPassword, user.Password) {
		return ErrPasswordIncorrect
	}

	// 加密新密码
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	return s.repo.Update(user)
}

// ResetPassword 重置密码（管理员）
func (s *UserService) ResetPassword(id uint, newPassword string) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return ErrUserNotFound
	}

	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	return s.repo.Update(user)
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	return s.repo.Delete(id)
}
