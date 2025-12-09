package handler

import (
	"beian_check_tool_server/internal/service"
	"beian_check_tool_server/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AliveRuleHandler struct {
	service *service.AliveRuleService
}

func NewAliveRuleHandler() *AliveRuleHandler {
	return &AliveRuleHandler{
		service: service.NewAliveRuleService(),
	}
}

// CreateRequest 创建规则请求
type CreateAliveRuleRequest struct {
	StatusCode  string `json:"statusCode"`
	Field       string `json:"field"`
	Regex       string `json:"regex"`
	AliveResult int    `json:"aliveResult"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	Priority    int    `json:"priority"`
}

// Create 创建存活规则
func (h *AliveRuleHandler) Create(c *gin.Context) {
	var req CreateAliveRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	rule, err := h.service.Create(req.StatusCode, req.Field, req.Regex, req.AliveResult, req.Description, req.Status, req.Priority)
	if err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, rule.ToResponse())
}

// UpdateRequest 更新规则请求
type UpdateAliveRuleRequest struct {
	StatusCode  string `json:"statusCode"`
	Field       string `json:"field"`
	Regex       string `json:"regex"`
	AliveResult int    `json:"aliveResult"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	Priority    int    `json:"priority"`
}

// Update 更新存活规则
func (h *AliveRuleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, "400", "无效的规则 ID")
		return
	}

	var req UpdateAliveRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "400", "参数错误: "+err.Error())
		return
	}

	rule, err := h.service.Update(uint(id), req.StatusCode, req.Field, req.Regex, req.AliveResult, req.Description, req.Status, req.Priority)
	if err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, rule.ToResponse())
}

// Delete 删除存活规则
func (h *AliveRuleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, "400", "无效的规则 ID")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		response.Error(c, "400", err.Error())
		return
	}

	response.Success(c, gin.H{"message": "删除成功"})
}

// Get 获取单个规则
func (h *AliveRuleHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, "400", "无效的规则 ID")
		return
	}

	rule, err := h.service.GetByID(uint(id))
	if err != nil {
		response.Error(c, "404", "规则不存在")
		return
	}

	response.Success(c, rule.ToResponse())
}

// GetList 获取规则列表
func (h *AliveRuleHandler) GetList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	statusCode := c.Query("statusCode")
	field := c.Query("field")

	var status *int
	if s := c.Query("status"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			status = &v
		}
	}

	rules, total, err := h.service.GetList(page, pageSize, statusCode, field, status)
	if err != nil {
		response.Error(c, "500", "获取规则列表失败")
		return
	}

	var ruleResponses []interface{}
	for _, r := range rules {
		ruleResponses = append(ruleResponses, r.ToResponse())
	}

	response.SuccessWithTotal(c, ruleResponses, total)
}

// GetAllEnabled 获取所有启用的规则
func (h *AliveRuleHandler) GetAllEnabled(c *gin.Context) {
	rules, err := h.service.GetAllEnabled()
	if err != nil {
		response.Error(c, "500", "获取规则列表失败")
		return
	}

	var ruleResponses []interface{}
	for _, r := range rules {
		ruleResponses = append(ruleResponses, r.ToResponse())
	}

	response.Success(c, ruleResponses)
}
