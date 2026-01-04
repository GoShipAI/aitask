package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/xiaobei/aitask/internal/dto"
	"github.com/xiaobei/aitask/internal/middleware"
	"github.com/xiaobei/aitask/internal/service"
	"github.com/xiaobei/aitask/pkg/response"
	"strconv"
)

type TaskHandler struct{}

func NewTaskHandler() *TaskHandler {
	return &TaskHandler{}
}

// ListTasks 获取用户的任务列表
// @Summary 获取任务列表
// @Tags 任务
// @Produce json
// @Param date query string false "日期 (YYYY-MM-DD)"
// @Success 200 {object} response.Response
// @Router /api/tasks [get]
// @Security BearerAuth
func (h *TaskHandler) ListTasks(c *gin.Context) {
	userID := middleware.GetUserID(c)
	date := c.Query("date")

	taskService := service.NewTaskService()
	tasks, err := taskService.ListTasks(c.Request.Context(), userID, date)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, tasks)
}

// GetTask 获取任务详情
// @Summary 获取任务详情
// @Tags 任务
// @Produce json
// @Param id path int true "任务ID"
// @Success 200 {object} response.Response
// @Router /api/tasks/{id} [get]
// @Security BearerAuth
func (h *TaskHandler) GetTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	taskService := service.NewTaskService()
	task, err := taskService.GetTask(c.Request.Context(), userID, uint(taskID))
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, task)
}

// UpdateTaskStatus 更新任务状态
// @Summary 更新任务状态
// @Tags 任务
// @Accept json
// @Produce json
// @Param id path int true "任务ID"
// @Param request body dto.UpdateTaskStatusRequest true "更新请求"
// @Success 200 {object} response.Response
// @Router /api/tasks/{id}/status [put]
// @Security BearerAuth
func (h *TaskHandler) UpdateTaskStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req dto.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.InvalidParams(c, err.Error())
		return
	}

	taskService := service.NewTaskService()
	task, err := taskService.UpdateTaskStatus(c.Request.Context(), userID, uint(taskID), req.Status)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, task)
}
