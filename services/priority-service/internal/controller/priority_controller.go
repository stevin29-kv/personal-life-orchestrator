package controller

import (
	"context"
	"os"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	prioritypb "github.com/stevin29-kv/personal-life-orchestrator/gen/priority"
	"github.com/stevin29-kv/personal-life-orchestrator/services/priority-service/internal/service"
)

// PriorityController handles gRPC requests for priority operations
type PriorityController struct {
	prioritypb.UnimplementedPriorityServiceServer
	priorityService service.PriorityServiceInterface
}

// NewPriorityController creates a new PriorityController instance
func NewPriorityController() (*PriorityController, error) {
	// Get service addresses from environment or use defaults
	taskAddr := getEnv("TASK_SERVICE_ADDR", "localhost:50051")
	calendarAddr := getEnv("CALENDAR_SERVICE_ADDR", "localhost:50051")
	userAddr := getEnv("USER_SERVICE_ADDR", "localhost:50051")
	
	priorityService, err := service.NewPriorityService(taskAddr, calendarAddr, userAddr)
	if err != nil {
		return nil, err
	}
	
	return &PriorityController{
		priorityService: priorityService,
	}, nil
}

// GetTodayPlan returns the action plan for today
func (c *PriorityController) GetTodayPlan(ctx context.Context, req *prioritypb.GetTodayPlanRequest) (*prioritypb.ActionPlan, error) {
	plan, err := c.priorityService.GetTodayPlan(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	
	return plan, nil
}

// GetNextAction returns the next recommended action
func (c *PriorityController) GetNextAction(ctx context.Context, req *prioritypb.GetNextActionRequest) (*prioritypb.Action, error) {
	action, err := c.priorityService.GetNextAction(ctx, req.UserId, req.CurrentEnergy, req.AvailableMinutes)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	
	if action == nil {
		return nil, status.Error(codes.NotFound, "no actions available")
	}
	
	return action, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
