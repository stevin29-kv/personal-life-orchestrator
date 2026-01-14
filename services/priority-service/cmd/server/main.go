package main

import (
	"log"

	"github.com/stevin29-kv/personal-life-orchestrator/pkg/config"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/logger"

	prioritypb "github.com/stevin29-kv/personal-life-orchestrator/gen/priority"
	"github.com/stevin29-kv/personal-life-orchestrator/services/priority-service/internal/controller"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load("priority-service")

	logger.Init(cfg.ServiceName, cfg.Environment)
	logr := logger.L()

	lis, err := grpcutil.Listen(cfg.GRPC.Port)
	if err != nil {
		logr.Fatal("failed to listen", zap.Error(err))
	}

	server := grpcutil.NewServer(logr)

	priorityController, err := controller.NewPriorityController()
	if err != nil {
		logr.Fatal("failed to create priority controller", zap.Error(err))
	}

	prioritypb.RegisterPriorityServiceServer(
		server,
		priorityController,
	)

	logr.Info("priority service running", zap.String("port", cfg.GRPC.Port))

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
