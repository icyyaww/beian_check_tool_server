package repository

import (
	"beian_check_tool_server/internal/model"

	"gorm.io/gorm"
)

type AliveRuleRepository struct {
	db *gorm.DB
}

func NewAliveRuleRepository() *AliveRuleRepository {
	return &AliveRuleRepository{db: model.DB}
}

// Create 创建存活规则
func (r *AliveRuleRepository) Create(rule *model.AliveRule) error {
	return r.db.Create(rule).Error
}

// Update 更新存活规则
func (r *AliveRuleRepository) Update(rule *model.AliveRule) error {
	return r.db.Save(rule).Error
}

// Delete 删除存活规则
func (r *AliveRuleRepository) Delete(id uint) error {
	return r.db.Delete(&model.AliveRule{}, id).Error
}

// FindByID 根据ID查找
func (r *AliveRuleRepository) FindByID(id uint) (*model.AliveRule, error) {
	var rule model.AliveRule
	err := r.db.First(&rule, id).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// FindAll 查询所有启用的规则
func (r *AliveRuleRepository) FindAll() ([]model.AliveRule, error) {
	var rules []model.AliveRule
	err := r.db.Where("status = ?", 1).Order("priority DESC").Find(&rules).Error
	return rules, err
}

// FindWithPagination 分页查询
func (r *AliveRuleRepository) FindWithPagination(page, pageSize int, statusCode, field string, status *int) ([]model.AliveRule, int64, error) {
	var rules []model.AliveRule
	var total int64

	query := r.db.Model(&model.AliveRule{})

	if statusCode != "" {
		query = query.Where("status_code LIKE ?", "%"+statusCode+"%")
	}
	if field != "" {
		query = query.Where("field LIKE ?", "%"+field+"%")
	}
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("priority DESC, id DESC").Offset(offset).Limit(pageSize).Find(&rules).Error
	return rules, total, err
}
