package service

import (
	"beian_check_tool_server/internal/model"
	"beian_check_tool_server/internal/repository"
	"errors"
	"regexp"
)

type AliveRuleService struct {
	repo *repository.AliveRuleRepository
}

func NewAliveRuleService() *AliveRuleService {
	return &AliveRuleService{
		repo: repository.NewAliveRuleRepository(),
	}
}

// Create 创建存活规则
func (s *AliveRuleService) Create(statusCode, field, regex string, aliveResult int, description string, status, priority int) (*model.AliveRule, error) {
	// 验证正则表达式是否合法
	if regex != "" {
		if _, err := regexp.Compile(regex); err != nil {
			return nil, errors.New("正则表达式格式不正确")
		}
	}

	rule := &model.AliveRule{
		StatusCode:  statusCode,
		Field:       field,
		Regex:       regex,
		AliveResult: aliveResult,
		Description: description,
		Status:      status,
		Priority:    priority,
	}

	if err := s.repo.Create(rule); err != nil {
		return nil, err
	}

	return rule, nil
}

// Update 更新存活规则
func (s *AliveRuleService) Update(id uint, statusCode, field, regex string, aliveResult int, description string, status, priority int) (*model.AliveRule, error) {
	rule, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("规则不存在")
	}

	// 验证正则表达式是否合法
	if regex != "" {
		if _, err := regexp.Compile(regex); err != nil {
			return nil, errors.New("正则表达式格式不正确")
		}
	}

	rule.StatusCode = statusCode
	rule.Field = field
	rule.Regex = regex
	rule.AliveResult = aliveResult
	rule.Description = description
	rule.Status = status
	rule.Priority = priority

	if err := s.repo.Update(rule); err != nil {
		return nil, err
	}

	return rule, nil
}

// Delete 删除存活规则
func (s *AliveRuleService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("规则不存在")
	}
	return s.repo.Delete(id)
}

// GetByID 根据ID获取规则
func (s *AliveRuleService) GetByID(id uint) (*model.AliveRule, error) {
	return s.repo.FindByID(id)
}

// GetList 获取规则列表
func (s *AliveRuleService) GetList(page, pageSize int, statusCode, field string, status *int) ([]model.AliveRule, int64, error) {
	return s.repo.FindWithPagination(page, pageSize, statusCode, field, status)
}

// GetAllEnabled 获取所有启用的规则
func (s *AliveRuleService) GetAllEnabled() ([]model.AliveRule, error) {
	return s.repo.FindAll()
}
