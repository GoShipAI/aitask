package llm

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xiaobei/aitask/internal/dto"
)

// ParseTasksFromResponse 解析 LLM 响应中的任务列表
func ParseTasksFromResponse(content string) ([]map[string]interface{}, error) {
	var result struct {
		Tasks []map[string]interface{} `json:"tasks"`
	}
	err := ParseResponse(content, &result)
	if err != nil {
		return nil, err
	}
	return result.Tasks, nil
}

// ParseWeightLossPlanFromResponse 解析 LLM 响应中的减肥计划
func ParseWeightLossPlanFromResponse(content string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := ParseResponse(content, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ParseAgentTaskResponse 解析 LLM 响应中的通用任务结构
func ParseAgentTaskResponse(content string) (*dto.AgentTaskResponse, error) {
	var result dto.AgentTaskResponse
	err := ParseResponse(content, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ParseResponse 通用解析函数，根据目标结构体解析 LLM 响应
func ParseResponse(content string, target interface{}) error {
	// 清理 Markdown 代码块
	content = cleanMarkdown(content)

	// 尝试直接解析 JSON
	if err := json.Unmarshal([]byte(content), target); err != nil {
		// 如果直接解析失败，尝试查找 JSON 对象
		start := strings.Index(content, "{")
		end := strings.LastIndex(content, "}")
		if start != -1 && end != -1 && end > start {
			jsonStr := content[start : end+1]
			if err := json.Unmarshal([]byte(jsonStr), target); err != nil {
				return fmt.Errorf("failed to parse JSON: %w", err)
			}
		} else {
			return fmt.Errorf("invalid JSON format")
		}
	}

	return nil
}

func cleanMarkdown(content string) string {
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```json") {
		content = strings.TrimPrefix(content, "```json")
		content = strings.TrimSuffix(content, "```")
	} else if strings.HasPrefix(content, "```") {
		content = strings.TrimPrefix(content, "```")
		content = strings.TrimSuffix(content, "```")
	}
	return strings.TrimSpace(content)
}
