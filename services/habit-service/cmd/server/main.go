package main

import (
	"log"

	"github.com/stevin29-kv/personal-life-orchestrator/pkg/config"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/logger"

	habitpb "github.com/stevin29-kv/personal-life-orchestrator/gen/habit"
	"github.com/stevin29-kv/personal-life-orchestrator/services/habit-service/internal/controller"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load("habit-service")

	logger.Init(cfg.ServiceName, cfg.Environment)
	logr := logger.L()

	lis, err := grpcutil.Listen(cfg.GRPC.Port)
	if err != nil {
		logr.Fatal("failed to listen", zap.Error(err))
	}

	server := grpcutil.NewServer(logr)

	habitpb.RegisterHabitServiceServer(
		server,
		controller.NewHabitController(),
	)

	logr.Info("habit service running", zap.String("port", cfg.GRPC.Port))

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
