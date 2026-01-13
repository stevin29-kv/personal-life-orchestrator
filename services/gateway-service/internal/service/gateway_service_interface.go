package service

import (
	"context"

	gatewaypb "github.com/stevin29-kv/personal-life-orchestrator/gen/gateway"
)

// GatewayServiceInterface defines the contract for gateway service operations
type GatewayServiceInterface interface {
	GetTodayDashboard(ctx context.Context, userID string) (*gatewaypb.GetTodayDashboardResponse, error)
}
