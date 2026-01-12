package controller

import (
	"context"

	gatewaypb "github.com/stevin29-kv/personal-life-orchestrator/gen/gateway"
	prioritypb "github.com/stevin29-kv/personal-life-orchestrator/gen/priority"
)

// GatewayController handles gRPC requests for gateway operations
type GatewayController struct {
	gatewaypb.UnimplementedGatewayServiceServer
	// TODO: Add service dependency
}

// NewGatewayController creates a new GatewayController instance
func NewGatewayController() *GatewayController {
	return &GatewayController{}
}

// GetTodayDashboard returns the today's dashboard data
func (c *GatewayController) GetTodayDashboard(ctx context.Context, req *gatewaypb.GetTodayDashboardRequest) (*gatewaypb.GetTodayDashboardResponse, error) {
	// TODO: Implement business logic
	return &gatewaypb.GetTodayDashboardResponse{
		Plan: &prioritypb.ActionPlan{
			Actions: []*prioritypb.Action{},
		},
	}, nil
}
