package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/xiaobei/aitask/internal/service"
	"github.com/xiaobei/aitask/pkg/response"
)

type AgentHandler struct{}

func NewAgentHandler() *AgentHandler {
	return &AgentHandler{}
}

// ListAgents 获取所有可用的 Agent
// @Summary 获取 Agent 列表
// @Tags Agent
// @Produce json
// @Success 200 {object} response.Response
// @Router /api/agents [get]
func (h *AgentHandler) ListAgents(c *gin.Context) {
	agentService := service.NewAgentService()
	agents, err := agentService.ListActiveAgents(c.Request.Context())
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}

	response.Success(c, agents)
}
