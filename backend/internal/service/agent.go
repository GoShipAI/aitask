package service

import (
	"context"
	"github.com/xiaobei/aitask/internal/model"
	"github.com/xiaobei/aitask/internal/repository"
)

type AgentService struct{}

func NewAgentService() *AgentService {
	return &AgentService{}
}

func (s *AgentService) ListActiveAgents(ctx context.Context) ([]model.Agent, error) {
	var agents []model.Agent
	err := repository.DB.Where("is_active = ?", true).Find(&agents).Error
	return agents, err
}

func (s *AgentService) GetAgent(ctx context.Context, agentID uint) (*model.Agent, error) {
	var agent model.Agent
	err := repository.DB.First(&agent, agentID).Error
	return &agent, err
}
