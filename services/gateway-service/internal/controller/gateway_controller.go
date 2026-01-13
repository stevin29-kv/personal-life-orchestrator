package controller

import (
	"context"
	"os"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	gatewaypb "github.com/stevin29-kv/personal-life-orchestrator/gen/gateway"
	"github.com/stevin29-kv/personal-life-orchestrator/services/gateway-service/internal/service"
)

// GatewayController handles gRPC requests for gateway operations
type GatewayController struct {
	gatewaypb.UnimplementedGatewayServiceServer
	gatewayService service.GatewayServiceInterface
}

// NewGatewayController creates a new GatewayController instance
func NewGatewayController() (*GatewayController, error) {
	// Get priority service address from environment or use default
	priorityAddr := getEnv("PRIORITY_SERVICE_ADDR", "localhost:50051")
	
	gatewayService, err := service.NewGatewayService(priorityAddr)
	if err != nil {
		return nil, err
	}
	
	return &GatewayController{
		gatewayService: gatewayService,
	}, nil
}

// GetTodayDashboard returns the today's dashboard data
func (c *GatewayController) GetTodayDashboard(ctx context.Context, req *gatewaypb.GetTodayDashboardRequest) (*gatewaypb.GetTodayDashboardResponse, error) {
	response, err := c.gatewayService.GetTodayDashboard(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	
	return response, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
