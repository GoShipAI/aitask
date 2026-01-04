package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"text/template"
	"time"

	"github.com/xiaobei/aitask/internal/model"
	"github.com/xiaobei/aitask/internal/repository"
	"github.com/xiaobei/aitask/pkg/llm"
)

type PlanService struct{}

func NewPlanService() *PlanService {
	return &PlanService{}
}

// 每日创建计划的最大次数
const MaxDailyPlanCreation = 5

// ErrDailyLimitExceeded 每日创建次数超限错误
var ErrDailyLimitExceeded = errors.New("daily_limit_exceeded")

// CheckDailyLimit 检查用户今日是否已达到创建上限
func (s *PlanService) CheckDailyLimit(ctx context.Context, userID uint) (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")

	err := repository.DB.Model(&model.Plan{}).
		Where("user_id = ? AND DATE(created_at) = ?", userID, today).
		Count(&count).Error

	return count, err
}

// GetRemainingCreations 获取用户今日剩余创建次数
func (s *PlanService) GetRemainingCreations(ctx context.Context, userID uint) (int, error) {
	count, err := s.CheckDailyLimit(ctx, userID)
	if err != nil {
		return 0, err
	}
	remaining := MaxDailyPlanCreation - int(count)
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}

func (s *PlanService) CreatePlan(ctx context.Context, userID, agentID uint, description string, chatRecords []string, formData map[string]string) (*model.Plan, error) {
	// 检查每日创建次数限制
	count, err := s.CheckDailyLimit(ctx, userID)
	if err != nil {
		return nil, err
	}
	if count >= MaxDailyPlanCreation {
		return nil, ErrDailyLimitExceeded
	}

	// 获取 Agent 信息
	agentService := NewAgentService()
	agent, err := agentService.GetAgent(ctx, agentID)
	if err != nil {
		return nil, err
	}

	// 创建计划
	plan := model.Plan{
		UserID:      userID,
		AgentID:     agentID,
		Description: description,
		Status:      "active",
	}

	if err := repository.DB.Create(&plan).Error; err != nil {
		return nil, err
	}

	// 使用 LLM 生成任务(带日志记录)
	tasks, err := s.generateTasksWithLog(ctx, userID, &plan.ID, agent, description, chatRecords, formData)
	if err != nil {
		return nil, err
	}

	// 保存任务
	for _, task := range tasks {
		task.PlanID = plan.ID
		task.UserID = userID
		if err := repository.DB.Create(&task).Error; err != nil {
			return nil, err
		}
	}

	// 增加 Agent 使用次数
	repository.DB.Model(&model.Agent{}).Where("id = ?", agentID).UpdateColumn("usage_count", repository.DB.Raw("usage_count + 1"))

	// 加载关联数据
	repository.DB.Preload("Agent").Preload("Tasks").First(&plan, plan.ID)

	return &plan, nil
}

func (s *PlanService) generateTasksWithLog(ctx context.Context, userID uint, planID *uint, agent *model.Agent, description string, chatRecords []string, formData map[string]string) ([]model.Task, error) {
	var tasks []model.Task
	now := time.Now()

	// 获取 LLM 客户端
	if llm.GlobalFactory == nil {
		return nil, fmt.Errorf("LLM factory not initialized")
	}

	client, err := llm.GlobalFactory.GetClient(llm.Provider(agent.Model))
	if err != nil {
		return nil, fmt.Errorf("failed to get LLM client: %w", err)
	}

	// 构建聊天上下文 JSON
	chatContext := s.buildChatContext(chatRecords)

	// 使用模板替换 Agent Prompt
	systemPrompt, err := s.renderPromptTemplate(agent.Prompt, formData, chatContext, now)
	if err != nil {
		return nil, fmt.Errorf("failed to render prompt template: %w", err)
	}

	messages := []llm.Message{
		{Role: "system", Content: systemPrompt + "\n\n你必须以 JSON 格式返回结果。"},
		{Role: "user", Content: "请根据以上信息生成任务计划。"},
	}

	// 使用 LLMLogService 记录调用
	logService := NewLLMLogService()
	response, err := logService.LogLLMCall(ctx, userID, planID, llm.Provider(agent.Model), "generate_tasks", messages, func() (*llm.Response, error) {
		// 创建一个独立的上下文，设置更长的超时时间（5分钟），避免HTTP请求超时影响LLM调用
		llmCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		return client.Chat(llmCtx, messages)
	})

	if err != nil {
		return nil, fmt.Errorf("LLM chat failed: %w", err)
	}

	if response == nil || response.Content == "" {
		return nil, fmt.Errorf("LLM returned empty response")
	}

	// 解析通用任务响应
	agentResponse, err := llm.ParseAgentTaskResponse(response.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tasks from LLM response: %w", err)
	}

	if len(agentResponse.DailyPlans) == 0 {
		return nil, fmt.Errorf("LLM returned empty plan")
	}

	// 转换为 Task 模型
	for _, dailyPlan := range agentResponse.DailyPlans {
		// 解析日期
		var scheduledAt time.Time
		var err error
		if dailyPlan.Date != "" {
			scheduledAt, err = time.Parse("2006-01-02", dailyPlan.Date)
			if err != nil {
				// 如果日期解析失败，使用当前日期加上偏移
				scheduledAt = now.AddDate(0, 0, dailyPlan.Day-1)
			}
		} else {
			// 如果没有日期，使用当前日期加上偏移
			scheduledAt = now.AddDate(0, 0, dailyPlan.Day-1)
		}

		// 处理当天的所有任务
		for _, task := range dailyPlan.Tasks {
			title := task.Title
			desc := task.Description
			taskType := task.Type

			if title == "" {
				title = "未命名任务"
			}
			if desc == "" {
				desc = "暂无描述"
			}

			// 转换 steps
			var steps model.TaskSteps
			if len(task.Steps) > 0 {
				for _, step := range task.Steps {
					steps = append(steps, model.TaskStep{
						Name:        step.Name,
						Description: step.Description,
					})
				}
			}

			tasks = append(tasks, model.Task{
				Type:        taskType,
				Title:       title,
				Description: desc,
				Steps:       steps,
				ExecuteAt:   task.ExecuteAt,
				Status:      "pending",
				ScheduledAt: scheduledAt,
			})
		}
	}

	return tasks, nil
}

func (s *PlanService) generateTasks(ctx context.Context, agent *model.Agent, description string) ([]model.Task, error) {
	var tasks []model.Task
	now := time.Now()

	// 获取 LLM 客户端
	if llm.GlobalFactory == nil {
		return nil, fmt.Errorf("LLM factory not initialized")
	}

	client, err := llm.GlobalFactory.GetClient(llm.Provider(agent.Model))
	if err != nil {
		return nil, fmt.Errorf("failed to get LLM client: %w", err)
	}

	// 构建包含 JSON 格式要求的提示词
	userPrompt := fmt.Sprintf(`请根据以下需求生成任务列表：%s

要求：
1. 将需求分解为具体的、可执行的任务
2. 每个任务都要有明确的标题和详细描述
3. 必须返回 JSON 格式，格式如下：
{
  "planTitle": "计划名称",
  "dailyPlans": [
    {
      "date": "2025-12-15",
      "tasks": [
        {
          "type": "任务类型",
          "title": "任务标题",
          "description": "具体内容"
        }
      ]
    }
  ]
}

请直接返回 JSON，不要包含其他内容。JSON 格式必须严格遵循上述结构。`, description)

	messages := []llm.Message{
		{Role: "system", Content: agent.Prompt + "\n\n你必须以 JSON 格式返回结果。"},
		{Role: "user", Content: userPrompt},
	}

	// 调用 LLM
	// 创建一个独立的上下文，设置更长的超时时间（5分钟），避免HTTP请求超时影响LLM调用
	llmCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	response, err := client.Chat(llmCtx, messages)
	if err != nil {
		return nil, fmt.Errorf("LLM chat failed: %w", err)
	}

	if response == nil || response.Content == "" {
		return nil, fmt.Errorf("LLM returned empty response")
	}

	// 解析通用任务响应
	agentResponse, err := llm.ParseAgentTaskResponse(response.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tasks from LLM response: %w", err)
	}

	if len(agentResponse.DailyPlans) == 0 {
		return nil, fmt.Errorf("LLM returned empty plan")
	}

	// 转换为 Task 模型
	for _, dailyPlan := range agentResponse.DailyPlans {
		// 解析日期
		var scheduledAt time.Time
		var err error
		if dailyPlan.Date != "" {
			scheduledAt, err = time.Parse("2006-01-02", dailyPlan.Date)
			if err != nil {
				// 如果日期解析失败，使用当前日期加上偏移
				scheduledAt = now.AddDate(0, 0, dailyPlan.Day-1)
			}
		} else {
			// 如果没有日期，使用当前日期加上偏移
			scheduledAt = now.AddDate(0, 0, dailyPlan.Day-1)
		}

		// 处理当天的所有任务
		for _, task := range dailyPlan.Tasks {
			title := task.Title
			desc := task.Description
			taskType := task.Type

			if title == "" {
				title = "未命名任务"
			}
			if desc == "" {
				desc = "暂无描述"
			}

			// 转换 steps
			var steps model.TaskSteps
			if len(task.Steps) > 0 {
				for _, step := range task.Steps {
					steps = append(steps, model.TaskStep{
						Name:        step.Name,
						Description: step.Description,
					})
				}
			}

			tasks = append(tasks, model.Task{
				Type:        taskType,
				Title:       title,
				Description: desc,
				Steps:       steps,
				ExecuteAt:   task.ExecuteAt,
				Status:      "pending",
				ScheduledAt: scheduledAt,
			})
		}
	}

	return tasks, nil
}

func (s *PlanService) GetPlan(ctx context.Context, userID, planID uint) (*model.Plan, error) {
	var plan model.Plan
	err := repository.DB.Where("id = ? AND user_id = ?", planID, userID).
		Preload("Agent").
		Preload("Tasks").
		Preload("PlanReport").
		First(&plan).Error
	return &plan, err
}

func (s *PlanService) ListPlans(ctx context.Context, userID uint, status string) ([]model.Plan, error) {
	var plans []model.Plan
	query := repository.DB.Where("user_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err := query.Preload("Agent").
		Preload("Tasks").
		Order("created_at DESC").
		Find(&plans).Error
	return plans, err
}

func (s *PlanService) CompletePlan(ctx context.Context, userID, planID uint) (*model.PlanReport, error) {
	// 获取计划
	plan, err := s.GetPlan(ctx, userID, planID)
	if err != nil {
		return nil, err
	}

	if plan.Status == "completed" {
		return nil, errors.New("plan already completed")
	}

	// 获取 Agent
	agentService := NewAgentService()
	agent, err := agentService.GetAgent(ctx, plan.AgentID)
	if err != nil {
		return nil, err
	}

	// 生成报告(带日志记录)
	report, err := s.generateReportWithLog(ctx, userID, agent, plan)
	if err != nil {
		return nil, err
	}

	// 更新计划状态
	now := time.Now()
	plan.Status = "completed"
	plan.CompletedAt = &now
	repository.DB.Save(&plan)

	return report, nil
}

func (s *PlanService) generateReportWithLog(ctx context.Context, userID uint, agent *model.Agent, plan *model.Plan) (*model.PlanReport, error) {
	// 统计任务完成情况
	var completedCount, totalCount int64
	repository.DB.Model(&model.Task{}).Where("plan_id = ?", plan.ID).Count(&totalCount)
	repository.DB.Model(&model.Task{}).Where("plan_id = ? AND status = ?", plan.ID, "completed").Count(&completedCount)

	// 获取 LLM 客户端
	if llm.GlobalFactory == nil {
		return nil, fmt.Errorf("LLM factory not initialized")
	}

	client, err := llm.GlobalFactory.GetClient(llm.Provider(agent.Model))
	if err != nil {
		return nil, fmt.Errorf("failed to get LLM client: %w", err)
	}

	// 构建报告生成提示
	prompt := fmt.Sprintf(
		`请为以下计划生成总结报告：

计划描述：%s
任务总数：%d
已完成任务：%d
完成率：%.1f%%

要求：
1. 分析计划完成情况
2. 总结计划亮点和成果
3. 提供改进建议
4. 报告应该专业、结构清晰
5. 直接返回报告内容，不要包含 JSON 等格式`,
		plan.Description,
		totalCount,
		completedCount,
		float64(completedCount)/float64(totalCount)*100,
	)

	messages := []llm.Message{
		{Role: "system", Content: agent.Prompt},
		{Role: "user", Content: prompt},
	}

	// 使用 LLMLogService 记录调用
	logService := NewLLMLogService()
	response, err := logService.LogLLMCall(ctx, userID, &plan.ID, llm.Provider(agent.Model), "generate_report", messages, func() (*llm.Response, error) {
		return client.Chat(ctx, messages)
	})

	if err != nil {
		return nil, fmt.Errorf("LLM chat failed: %w", err)
	}

	if response == nil || response.Content == "" {
		return nil, fmt.Errorf("LLM returned empty response")
	}

	// 创建报告
	report := model.PlanReport{
		PlanID:    plan.ID,
		UserID:    plan.UserID,
		Content:   response.Content,
		TokenUsed: response.TokenUsed,
	}

	if err := repository.DB.Create(&report).Error; err != nil {
		return nil, fmt.Errorf("failed to save report: %w", err)
	}

	return &report, nil
}

func (s *PlanService) generateReport(ctx context.Context, agent *model.Agent, plan *model.Plan) (*model.PlanReport, error) {
	// 统计任务完成情况
	var completedCount, totalCount int64
	repository.DB.Model(&model.Task{}).Where("plan_id = ?", plan.ID).Count(&totalCount)
	repository.DB.Model(&model.Task{}).Where("plan_id = ? AND status = ?", plan.ID, "completed").Count(&completedCount)

	// 获取 LLM 客户端
	if llm.GlobalFactory == nil {
		return nil, fmt.Errorf("LLM factory not initialized")
	}

	client, err := llm.GlobalFactory.GetClient(llm.Provider(agent.Model))
	if err != nil {
		return nil, fmt.Errorf("failed to get LLM client: %w", err)
	}

	// 构建报告生成提示
	prompt := fmt.Sprintf(
		`请为以下计划生成总结报告：

计划描述：%s
任务总数：%d
已完成任务：%d
完成率：%.1f%%

要求：
1. 分析计划完成情况
2. 总结计划亮点和成果
3. 提供改进建议
4. 报告应该专业、结构清晰
5. 直接返回报告内容，不要包含 JSON 等格式`,
		plan.Description,
		totalCount,
		completedCount,
		float64(completedCount)/float64(totalCount)*100,
	)

	messages := []llm.Message{
		{Role: "system", Content: agent.Prompt},
		{Role: "user", Content: prompt},
	}

	// 调用 LLM
	response, err := client.Chat(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("LLM chat failed: %w", err)
	}

	if response == nil || response.Content == "" {
		return nil, fmt.Errorf("LLM returned empty response")
	}

	// 创建报告
	report := model.PlanReport{
		PlanID:    plan.ID,
		UserID:    plan.UserID,
		Content:   response.Content,
		TokenUsed: response.TokenUsed,
	}

	if err := repository.DB.Create(&report).Error; err != nil {
		return nil, fmt.Errorf("failed to save report: %w", err)
	}

	return &report, nil
}

// buildChatContext 构建聊天上下文 JSON 字符串
func (s *PlanService) buildChatContext(chatRecords []string) string {
	if len(chatRecords) == 0 {
		return `{"messages": []}`
	}

	type chatMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}

	type chatContextData struct {
		Messages []chatMessage `json:"messages"`
	}

	var messages []chatMessage
	for i, record := range chatRecords {
		// 奇数索引为用户消息，偶数索引为 AI 回复（简化处理，实际都当作用户输入）
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		messages = append(messages, chatMessage{
			Role:    role,
			Content: record,
		})
	}

	data := chatContextData{Messages: messages}
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return `{"messages": []}`
	}
	return string(jsonBytes)
}

// renderPromptTemplate 渲染提示词模板，替换所有变量
func (s *PlanService) renderPromptTemplate(promptTemplate string, formData map[string]string, chatContext string, now time.Time) (string, error) {
	// 构建模板数据
	data := make(map[string]interface{})

	// 添加表单数据
	if formData != nil {
		for k, v := range formData {
			data[k] = v
		}
	}

	// 添加系统变量
	data["chatContext"] = chatContext
	data["today"] = now.Format("2006-01-02")

	// 处理特殊默认值：如果 startDate 为空或为 "today"，设置为今天
	if startDate, ok := data["startDate"].(string); !ok || startDate == "" || startDate == "today" {
		data["startDate"] = now.Format("2006-01-02")
	}

	// 解析并执行模板
	tmpl, err := template.New("prompt").Parse(promptTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}
