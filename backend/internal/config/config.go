package config

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	WeChat   WeChatConfig   `mapstructure:"wechat"`
	LLM      LLMConfig      `mapstructure:"llm"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

type ServerConfig struct {
	Port int `mapstructure:"port"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

type WeChatConfig struct {
	AppID  string `mapstructure:"appid"`
	Secret string `mapstructure:"secret"`
	// 公众号配置（用于H5网页授权）
	MPAppID  string `mapstructure:"mp_appid"`
	MPSecret string `mapstructure:"mp_secret"`
}

type LLMConfig struct {
	OpenAI  OpenAIConfig  `mapstructure:"openai"`
	Gemini  GeminiConfig  `mapstructure:"gemini"`
	Bailian BailianConfig `mapstructure:"bailian"`
	Doubao  DoubaoConfig  `mapstructure:"doubao"`
}

type OpenAIConfig struct {
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
}

type GeminiConfig struct {
	APIKey string `mapstructure:"api_key"`
}

type BailianConfig struct {
	APIKey string `mapstructure:"api_key"`
	AppId  string `mapstructure:"app_id"`
}

type DoubaoConfig struct {
	APIKey string `mapstructure:"api_key"`
}

type LoggingConfig struct {
	EnableUserInputLog bool   `mapstructure:"enable_user_input_log"` // 是否记录用户输入
	ChatLogFile        string `mapstructure:"chat_log_file"`         // 聊天记录文件路径
}

var Cfg *Config

func Load(configPath string) error {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("error reading config file: %w", err)
	}

	log.Printf("Successfully read config file: %s", configPath)
	log.Printf("Raw database name from config: %s", viper.GetString("database.name"))
	log.Printf("Raw JWT expire hours from config: %d", viper.GetInt("jwt.expire_hours"))

	Cfg = &Config{}
	if err := viper.Unmarshal(Cfg); err != nil {
		return fmt.Errorf("error unmarshaling config: %w", err)
	}

	log.Printf("JWT ExpireHours from config: %d", Cfg.JWT.ExpireHours)
	log.Printf("Parsed database config: %+v", Cfg.Database)
	return nil
}
