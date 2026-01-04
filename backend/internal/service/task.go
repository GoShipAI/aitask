package service

import (
	"context"
	"sort"
	"time"

	"github.com/xiaobei/aitask/internal/dto"
	"github.com/xiaobei/aitask/internal/model"
	"github.com/xiaobei/aitask/internal/repository"
)

type TaskService struct{}

func NewTaskService() *TaskService {
	return &TaskService{}
}

// ListTasks 返回按计划分组的任务列表
// 计划按创建时间倒序，计划内的任务按创建时间正序
func (s *TaskService) ListTasks(ctx context.Context, userID uint, date string) ([]dto.PlanGroup, error) {
	// 只返回未完成计划的任务
	query := repository.DB.Where("tasks.user_id = ?", userID).
		Joins("JOIN plans ON tasks.plan_id = plans.id").
		Where("plans.status != ?", "completed")

	if date != "" {
		// 按日期筛选
		startDate, err := time.Parse("2006-01-02", date)
		if err == nil {
			endDate := startDate.Add(24 * time.Hour)
			query = query.Where("tasks.scheduled_at >= ? AND tasks.scheduled_at < ?", startDate, endDate)
		}
	}

	var tasks []model.Task
	err := query.Preload("Plan").Preload("Plan.Agent").Order("tasks.created_at ASC").Find(&tasks).Error
	if err != nil {
		return nil, err
	}

	// 按计划分组
	planMap := make(map[uint]*dto.PlanGroup)
	for _, task := range tasks {
		if _, exists := planMap[task.PlanID]; !exists {
			plan := task.Plan
			plan.Tasks = nil // 清除 Plan 中的 Tasks 避免重复
			planMap[task.PlanID] = &dto.PlanGroup{
				Plan:  plan,
				Tasks: []model.Task{},
			}
		}
		// 清除 task 中的 Plan 引用避免重复数据
		taskCopy := task
		taskCopy.Plan = model.Plan{}
		planMap[task.PlanID].Tasks = append(planMap[task.PlanID].Tasks, taskCopy)
	}

	// 转为切片并按计划创建时间倒序排序
	result := make([]dto.PlanGroup, 0, len(planMap))
	for _, group := range planMap {
		result = append(result, *group)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Plan.CreatedAt.After(result[j].Plan.CreatedAt)
	})

	return result, nil
}

func (s *TaskService) GetTask(ctx context.Context, userID, taskID uint) (*model.Task, error) {
	var task model.Task
	err := repository.DB.Where("tasks.id = ? AND tasks.user_id = ?", taskID, userID).
		Joins("JOIN plans ON tasks.plan_id = plans.id").
		Where("plans.status != ?", "completed").
		Preload("Plan").Preload("Plan.Agent").
		First(&task).Error
	return &task, err
}

func (s *TaskService) UpdateTaskStatus(ctx context.Context, userID, taskID uint, status string) (*model.Task, error) {
	task, err := s.GetTask(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	task.Status = status
	if status == "completed" {
		now := time.Now()
		task.CompletedAt = &now
	}

	if err := repository.DB.Save(&task).Error; err != nil {
		return nil, err
	}

	return task, nil
}
