package main

import (
	"log"

	"github.com/stevin29-kv/personal-life-orchestrator/pkg/config"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/logger"

	gatewaypb "github.com/stevin29-kv/personal-life-orchestrator/gen/gateway"
	"github.com/stevin29-kv/personal-life-orchestrator/services/gateway-service/internal/controller"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load("gateway-service")

	logger.Init(cfg.ServiceName, cfg.Environment)
	logr := logger.L()

	lis, err := grpcutil.Listen(cfg.GRPC.Port)
	if err != nil {
		logr.Fatal("failed to listen", zap.Error(err))
	}

	server := grpcutil.NewServer(logr)

	gatewayController, err := controller.NewGatewayController()
	if err != nil {
		logr.Fatal("failed to create gateway controller", zap.Error(err))
	}
	
	gatewaypb.RegisterGatewayServiceServer(
		server,
		gatewayController,
	)

	logr.Info("gateway service running", zap.String("port", cfg.GRPC.Port))

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
