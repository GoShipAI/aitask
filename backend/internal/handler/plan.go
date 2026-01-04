package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xiaobei/aitask/internal/dto"
	"github.com/xiaobei/aitask/internal/middleware"
	"github.com/xiaobei/aitask/internal/service"
	"github.com/xiaobei/aitask/pkg/response"
)

type PlanHandler struct{}

func NewPlanHandler() *PlanHandler {
	return &PlanHandler{}
}

// CreatePlan 创建计划并生成任务
// @Summary 创建计划
// @Tags 计划
// @Accept json
// @Produce json
// @Param request body dto.CreatePlanRequest true "创建计划请求"
// @Success 200 {object} response.Response
// @Router /api/plans [post]
// @Security BearerAuth
func (h *PlanHandler) CreatePlan(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req dto.CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.InvalidParams(c, err.Error())
		return
	}

	planService := service.NewPlanService()
	plan, err := planService.CreatePlan(c.Request.Context(), userID, req.AgentID, req.Description, req.ChatRecords, req.FormData)
	if err != nil {
		if err == service.ErrDailyLimitExceeded {
			response.RateLimit(c, "今日创建次数已达上限，请明天再来")
			return
		}
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, plan)
}

// GetPlan 获取计划详情
// @Summary 获取计划详情
// @Tags 计划
// @Produce json
// @Param id path int true "计划ID"
// @Success 200 {object} response.Response
// @Router /api/plans/{id} [get]
// @Security BearerAuth
func (h *PlanHandler) GetPlan(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	planService := service.NewPlanService()
	plan, err := planService.GetPlan(c.Request.Context(), userID, uint(planID))
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, plan)
}

// ListPlans 获取用户的计划列表
// @Summary 获取计划列表
// @Tags 计划
// @Produce json
// @Param status query string false "计划状态过滤 (active, completed, cancelled)"
// @Success 200 {object} response.Response
// @Router /api/plans [get]
// @Security BearerAuth
func (h *PlanHandler) ListPlans(c *gin.Context) {
	userID := middleware.GetUserID(c)
	status := c.Query("status")

	planService := service.NewPlanService()
	plans, err := planService.ListPlans(c.Request.Context(), userID, status)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, plans)
}

// CompletePlan 完成计划并生成报告
// @Summary 完成计划
// @Tags 计划
// @Produce json
// @Param id path int true "计划ID"
// @Success 200 {object} response.Response
// @Router /api/plans/{id}/complete [post]
// @Security BearerAuth
func (h *PlanHandler) CompletePlan(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	planService := service.NewPlanService()
	report, err := planService.CompletePlan(c.Request.Context(), userID, uint(planID))
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, report)
}
