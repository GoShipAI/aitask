package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/xiaobei/aitask/internal/model"
	"github.com/xiaobei/aitask/internal/repository"
	"github.com/xiaobei/aitask/pkg/llm"
)

type LLMLogService struct{}

func NewLLMLogService() *LLMLogService {
	return &LLMLogService{}
}

// CreateLog 创建 LLM 调用记录
func (s *LLMLogService) CreateLog(log *model.LLMCallLog) error {
	return repository.DB.Create(log).Error
}

// LogLLMCall 记录 LLM 调用并执行
func (s *LLMLogService) LogLLMCall(
	ctx context.Context,
	userID uint,
	planID *uint,
	provider llm.Provider,
	purpose string,
	messages []llm.Message,
	execute func() (*llm.Response, error),
) (*llm.Response, error) {
	startTime := time.Now()

	// 序列化 messages 作为 prompt
	promptBytes, _ := json.Marshal(messages)
	promptStr := string(promptBytes)

	log := &model.LLMCallLog{
		UserID:   userID,
		PlanID:   planID,
		Provider: string(provider),
		Purpose:  purpose,
		Prompt:   promptStr,
		Success:  false,
	}

	// 执行 LLM 调用
	response, err := execute()
	duration := time.Since(startTime).Milliseconds()
	log.Duration = int(duration)

	if err != nil {
		// 调用失败
		log.Error = err.Error()
		s.CreateLog(log)
		return nil, err
	}

	// 调用成功
	log.Success = true
	log.Response = response.Content
	log.TokenUsed = response.TokenUsed
	s.CreateLog(log)

	return response, nil
}

// GetUserLogs 获取用户的调用记录
func (s *LLMLogService) GetUserLogs(ctx context.Context, userID uint, limit int) ([]model.LLMCallLog, error) {
	var logs []model.LLMCallLog
	query := repository.DB.Where("user_id = ?", userID).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	err := query.Find(&logs).Error
	return logs, err
}

// GetPlanLogs 获取计划的调用记录
func (s *LLMLogService) GetPlanLogs(ctx context.Context, planID uint) ([]model.LLMCallLog, error) {
	var logs []model.LLMCallLog
	err := repository.DB.Where("plan_id = ?", planID).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}

// GetTokenUsageStats 获取用户的 token 使用统计
func (s *LLMLogService) GetTokenUsageStats(ctx context.Context, userID uint) (map[string]interface{}, error) {
	var totalTokens int64
	var callCount int64

	repository.DB.Model(&model.LLMCallLog{}).
		Where("user_id = ? AND success = ?", userID, true).
		Count(&callCount)

	repository.DB.Model(&model.LLMCallLog{}).
		Where("user_id = ? AND success = ?", userID, true).
		Select("COALESCE(SUM(token_used), 0)").
		Scan(&totalTokens)

	// 按提供商统计
	var providerStats []struct {
		Provider  string
		Tokens    int64
		CallCount int64
	}

	repository.DB.Model(&model.LLMCallLog{}).
		Where("user_id = ? AND success = ?", userID, true).
		Select("provider, COALESCE(SUM(token_used), 0) as tokens, COUNT(*) as call_count").
		Group("provider").
		Scan(&providerStats)

	stats := map[string]interface{}{
		"totalTokens":   totalTokens,
		"totalCalls":    callCount,
		"providerStats": providerStats,
	}

	return stats, nil
}
