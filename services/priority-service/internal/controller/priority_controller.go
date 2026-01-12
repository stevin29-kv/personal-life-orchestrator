package controller

import (
	"context"

	prioritypb "github.com/stevin29-kv/personal-life-orchestrator/gen/priority"
)

// PriorityController handles gRPC requests for priority operations
type PriorityController struct {
	prioritypb.UnimplementedPriorityServiceServer
	// TODO: Add service dependency
}

// NewPriorityController creates a new PriorityController instance
func NewPriorityController() *PriorityController {
	return &PriorityController{}
}

// GetTodayPlan returns the action plan for today
func (c *PriorityController) GetTodayPlan(ctx context.Context, req *prioritypb.GetTodayPlanRequest) (*prioritypb.ActionPlan, error) {
	// TODO: Implement business logic
	return &prioritypb.ActionPlan{
		Actions: []*prioritypb.Action{},
	}, nil
}

// GetNextAction returns the next recommended action
func (c *PriorityController) GetNextAction(ctx context.Context, req *prioritypb.GetNextActionRequest) (*prioritypb.Action, error) {
	// TODO: Implement business logic
	return &prioritypb.Action{
		SourceId:        "task-123",
		Type:            prioritypb.ActionType_TASK,
		Title:           "Sample Task",
		Effort:          0,
		EstimatedMinutes: 30,
		Score:           0.8,
	}, nil
}
