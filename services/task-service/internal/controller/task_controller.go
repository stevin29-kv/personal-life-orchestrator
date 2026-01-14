package controller

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	taskpb "github.com/stevin29-kv/personal-life-orchestrator/gen/task"
	"github.com/stevin29-kv/personal-life-orchestrator/services/task-service/internal/repository"
	"github.com/stevin29-kv/personal-life-orchestrator/services/task-service/internal/service"
)

// TaskController handles gRPC requests for task operations
type TaskController struct {
	taskpb.UnimplementedTaskServiceServer
	taskService service.TaskServiceInterface
}

// NewTaskController creates a new TaskController instance
func NewTaskController(db *gorm.DB, logr *zap.Logger) *TaskController {
	repo := repository.NewTaskRepository(db, logr)
	taskService := service.NewTaskService(repo)
	
	return &TaskController{
		taskService: taskService,
	}
}

// CreateTask creates a new task
func (c *TaskController) CreateTask(ctx context.Context, req *taskpb.CreateTaskRequest) (*taskpb.Task, error) {
	task, err := c.taskService.CreateTask(req.UserId, req.Title, int32(req.Effort), req.DueAtUnix)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	
	var dueAtUnix int64
	if task.DueAtUnix != nil {
		dueAtUnix = *task.DueAtUnix
	}
	
	return &taskpb.Task{
		Id:        task.ID,
		UserId:    task.UserID,
		Title:     task.Title,
		Effort:    commonpb.EffortLevel(task.Effort),
		DueAtUnix: dueAtUnix,
		Status:    taskpb.TaskStatus(task.Status),
	}, nil
}

// ListPendingTasks lists all pending tasks for a user
func (c *TaskController) ListPendingTasks(ctx context.Context, req *taskpb.ListPendingTasksRequest) (*taskpb.TaskList, error) {
	tasks, err := c.taskService.ListPendingTasks(req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	
	pbTasks := make([]*taskpb.Task, len(tasks))
	for i, task := range tasks {
		var dueAtUnix int64
		if task.DueAtUnix != nil {
			dueAtUnix = *task.DueAtUnix
		}
		
		pbTasks[i] = &taskpb.Task{
			Id:        task.ID,
			UserId:    task.UserID,
			Title:     task.Title,
			Effort:    commonpb.EffortLevel(task.Effort),
			DueAtUnix: dueAtUnix,
			Status:    taskpb.TaskStatus(task.Status),
		}
	}
	
	return &taskpb.TaskList{
		Tasks: pbTasks,
	}, nil
}

// CompleteTask marks a task as completed
func (c *TaskController) CompleteTask(ctx context.Context, req *taskpb.CompleteTaskRequest) (*commonpb.Empty, error) {
	if err := c.taskService.CompleteTask(req.TaskId); err != nil {
		return nil, status.Error(codes.NotFound, "task not found")
	}
	
	return &commonpb.Empty{}, nil
}
