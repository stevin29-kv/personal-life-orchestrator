package service

import (
	"context"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	prioritypb "github.com/stevin29-kv/personal-life-orchestrator/gen/priority"
)

// PriorityServiceInterface defines the contract for priority service operations
type PriorityServiceInterface interface {
	GetTodayPlan(ctx context.Context, userID string) (*prioritypb.ActionPlan, error)
	GetNextAction(ctx context.Context, userID string, currentEnergy commonpb.EnergyLevel, availableMinutes int32) (*prioritypb.Action, error)
}
