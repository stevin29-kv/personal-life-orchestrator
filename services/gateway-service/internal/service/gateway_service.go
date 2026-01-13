package service

import (
	"context"

	gatewaypb "github.com/stevin29-kv/personal-life-orchestrator/gen/gateway"
	prioritypb "github.com/stevin29-kv/personal-life-orchestrator/gen/priority"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"
)

// GatewayService contains business logic for gateway operations
type GatewayService struct {
	priorityClient prioritypb.PriorityServiceClient
}

// NewGatewayService creates a new gateway service
func NewGatewayService(priorityAddr string) (GatewayServiceInterface, error) {
	conn, err := grpcutil.Dial(priorityAddr)
	if err != nil {
		return nil, err
	}
	
	return &GatewayService{
		priorityClient: prioritypb.NewPriorityServiceClient(conn),
	}, nil
}

// GetTodayDashboard returns today's dashboard data
func (s *GatewayService) GetTodayDashboard(ctx context.Context, userID string) (*gatewaypb.GetTodayDashboardResponse, error) {
	// Call Priority Service to get the action plan
	plan, err := s.priorityClient.GetTodayPlan(ctx, &prioritypb.GetTodayPlanRequest{
		UserId: userID,
	})
	if err != nil {
		return nil, err
	}
	
	// Gateway response uses priority.ActionPlan directly (as defined in proto)
	return &gatewaypb.GetTodayDashboardResponse{
		Plan: plan,
	}, nil
}
