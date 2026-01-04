package llm

import (
	"context"
	"encoding/json"
	"strings"
)

// MockClient 模拟 LLM 客户端，用于开发和测试
type MockClient struct {
	provider Provider
}

func NewMockClient(provider Provider) *MockClient {
	return &MockClient{provider: provider}
}

func (c *MockClient) Chat(ctx context.Context, messages []Message) (*Response, error) {
	// 获取最后一条用户消息
	var userMessage string
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			userMessage = messages[i].Content
			break
		}
	}

	// 根据消息内容生成模拟响应
	content := c.generateMockResponse(userMessage)

	return &Response{
		Content:   content,
		TokenUsed: len(content) / 4, // 简单估算 token 数量
	}, nil
}

func (c *MockClient) generateMockResponse(userMessage string) string {
	// 如果是请求生成任务列表
	if strings.Contains(userMessage, "任务列表") || strings.Contains(userMessage, "task") {
		return c.generateTaskList(userMessage)
	}

	// 如果是请求生成报告
	if strings.Contains(userMessage, "报告") || strings.Contains(userMessage, "总结") || strings.Contains(userMessage, "report") {
		return c.generateReport(userMessage)
	}

	return "这是一个模拟响应"
}

func (c *MockClient) generateTaskList(userMessage string) string {
	tasks := []map[string]interface{}{
		{
			"title":       "需求分析",
			"description": "分析计划需求，明确目标和范围",
			"priority":    "high",
		},
		{
			"title":       "技术方案设计",
			"description": "设计技术架构和实现方案",
			"priority":    "high",
		},
		{
			"title":       "开发实现",
			"description": "按照方案进行功能开发",
			"priority":    "medium",
		},
		{
			"title":       "测试验证",
			"description": "进行功能测试和性能测试",
			"priority":    "medium",
		},
		{
			"title":       "部署上线",
			"description": "将计划部署到生产环境",
			"priority":    "low",
		},
	}

	// 转换为 JSON
	data, _ := json.Marshal(map[string]interface{}{
		"tasks": tasks,
	})

	return string(data)
}

func (c *MockClient) generateReport(userMessage string) string {
	report := map[string]interface{}{
		"summary": "计划已成功完成所有计划任务",
		"details": map[string]interface{}{
			"completedTasks": 5,
			"totalTasks":     5,
			"successRate":    100,
		},
		"highlights": []string{
			"所有任务按时完成",
			"代码质量良好",
			"测试覆盖率达标",
		},
		"suggestions": []string{
			"建议继续保持良好的开发习惯",
			"可以考虑增加自动化测试",
		},
	}

	data, _ := json.Marshal(report)
	return string(data)
}
