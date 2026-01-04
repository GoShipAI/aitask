package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// BailianClient 阿里百炼客户端
type BailianClient struct {
	apiKey string
	client *http.Client
}

type BailianConfig struct {
	APIKey string
	AppId  string // 兼容旧配置，实际不再使用
}

// OpenAI兼容的请求结构
type openaiCompatibleRequest struct {
	Model       string          `json:"model"`
	Messages    []openaiMessage `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
}

type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OpenAI兼容的响应结构
type openaiCompatibleResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

func NewBailianClient(config BailianConfig) *BailianClient {
	return &BailianClient{
		apiKey: config.APIKey,
		client: &http.Client{
			Timeout: 5 * time.Minute, // 大模型调用可能需要较长时间，设置5分钟超时
		},
	}
}

func (c *BailianClient) Chat(ctx context.Context, messages []Message) (*Response, error) {
	// 转换消息格式
	openaiMessages := make([]openaiMessage, len(messages))
	for i, msg := range messages {
		openaiMessages[i] = openaiMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	// 构建请求（使用OpenAI兼容格式）
	reqBody := openaiCompatibleRequest{
		Model:    "qwen-plus", // 默认使用qwen-plus模型
		Messages: openaiMessages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// 创建 HTTP 请求（使用OpenAI兼容API端点）
	url := "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	// 发送请求
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	// 解析响应
	var openaiResp openaiCompatibleResponse
	if err := json.Unmarshal(body, &openaiResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return &Response{
		Content:   openaiResp.Choices[0].Message.Content,
		TokenUsed: openaiResp.Usage.TotalTokens,
	}, nil
}
