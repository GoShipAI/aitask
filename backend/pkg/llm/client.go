package llm

import (
	"context"
	"errors"
)

type Provider string

const (
	ProviderOpenAI   Provider = "openai"
	ProviderGemini   Provider = "gemini"
	ProviderBailian  Provider = "bailian"
	ProviderDoubao   Provider = "doubao"
)

type Client interface {
	Chat(ctx context.Context, messages []Message) (*Response, error)
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Response struct {
	Content   string `json:"content"`
	TokenUsed int    `json:"tokenUsed"`
}

type ClientFactory struct {
	clients map[Provider]Client
}

// GlobalFactory 全局 LLM 客户端工厂
var GlobalFactory *ClientFactory

func NewClientFactory() *ClientFactory {
	return &ClientFactory{
		clients: make(map[Provider]Client),
	}
}

func (f *ClientFactory) Register(provider Provider, client Client) {
	f.clients[provider] = client
}

func (f *ClientFactory) GetClient(provider Provider) (Client, error) {
	client, ok := f.clients[provider]
	if !ok {
		return nil, errors.New("unsupported LLM provider: " + string(provider))
	}
	return client, nil
}

// TODO: 实现各个 LLM 提供商的具体客户端
// - OpenAIClient
// - GeminiClient
// - BailianClient
// - DoubaoClient
