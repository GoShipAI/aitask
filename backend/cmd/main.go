package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/xiaobei/aitask/internal/config"
	"github.com/xiaobei/aitask/internal/handler"
	"github.com/xiaobei/aitask/internal/middleware"
	"github.com/xiaobei/aitask/internal/repository"
	"github.com/xiaobei/aitask/pkg/llm"
	"github.com/xiaobei/aitask/pkg/logger"
)

// @title AI Task Management API
// @version 1.0
// @description AI 驱动的任务管理系统 API
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config.dev.yaml", "Path to the configuration file")
	flag.Parse()

	// 加载配置
	if err := config.Load(configPath); err != nil {
		log.Fatalf("Failed to load config from %s: %v", configPath, err)
	}

	// 初始化日志
	if err := logger.Init(); err != nil {
		log.Fatal("Failed to init logger:", err)
	}

	// 初始化数据库
	if err := repository.InitDB(); err != nil {
		log.Fatal("Failed to init database:", err)
	}

	// 初始化 Redis
	if err := repository.InitRedis(); err != nil {
		log.Fatal("Failed to init redis:", err)
	}

	// 初始化 LLM 客户端工厂
	llm.GlobalFactory = llm.NewClientFactory()

	// 注册阿里百炼客户端
	if config.Cfg.LLM.Bailian.APIKey != "" {
		bailianClient := llm.NewBailianClient(llm.BailianConfig{
			APIKey: config.Cfg.LLM.Bailian.APIKey,
			AppId:  config.Cfg.LLM.Bailian.AppId, // 兼容旧配置，实际不再使用
		})
		llm.GlobalFactory.Register(llm.ProviderBailian, bailianClient)
		logger.Info("Registered Bailian LLM client")
	} else {
		logger.Warn("Bailian API Key not configured")
	}

	// TODO: 注册其他 LLM 提供商客户端
	// llm.GlobalFactory.Register(llm.ProviderOpenAI, openai.NewClient(...))
	// llm.GlobalFactory.Register(llm.ProviderGemini, gemini.NewClient(...))
	// llm.GlobalFactory.Register(llm.ProviderDoubao, doubao.NewClient(...))

	// 设置 Gin
	r := gin.Default()

	// 中间件
	r.Use(middleware.CORSMiddleware())

	// 路由
	setupRoutes(r)

	// 启动服务器
	addr := fmt.Sprintf(":%d", config.Cfg.Server.Port)
	logger.Info("Server starting on " + addr)
	if err := r.Run(addr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func setupRoutes(r *gin.Engine) {
	// 初始化 handlers
	authHandler := handler.NewAuthHandler()
	agentHandler := handler.NewAgentHandler()
	planHandler := handler.NewPlanHandler()
	taskHandler := handler.NewTaskHandler()

	api := r.Group("/api")

	// 认证相关
	auth := api.Group("/auth")
	{
		auth.POST("/wechat/login", authHandler.WeChatLogin)      // 小程序登录
		auth.POST("/wechat/h5/login", authHandler.WeChatH5Login) // 公众号H5登录
		auth.POST("/register", authHandler.Register)             // 用户名密码注册
		auth.POST("/login", authHandler.Login)                   // 用户名密码登录
	}

	// Agent 相关（公开）
	api.GET("/agents", agentHandler.ListAgents)

	// 需要认证的路由
	authorized := api.Group("")
	authorized.Use(middleware.AuthMiddleware())
	{
		// 项目相关
		authorized.POST("/plans", planHandler.CreatePlan)
		authorized.GET("/plans", planHandler.ListPlans)
		authorized.GET("/plans/:id", planHandler.GetPlan)
		authorized.POST("/plans/:id/complete", planHandler.CompletePlan)

		// 任务相关
		authorized.GET("/tasks", taskHandler.ListTasks)
		authorized.GET("/tasks/:id", taskHandler.GetTask)
		authorized.PUT("/tasks/:id/status", taskHandler.UpdateTaskStatus)
	}
}
