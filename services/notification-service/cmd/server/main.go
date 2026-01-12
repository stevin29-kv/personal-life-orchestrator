package main

import (
	"log"

	"github.com/stevin29-kv/personal-life-orchestrator/pkg/config"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/logger"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"

	notificationpb "github.com/stevin29-kv/personal-life-orchestrator/gen/notification"
	"github.com/stevin29-kv/personal-life-orchestrator/services/notification-service/internal/controller"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load("notification-service")

	logger.Init(cfg.ServiceName, cfg.Environment)
	logr := logger.L()

	lis, err := grpcutil.Listen(cfg.GRPC.Port)
	if err != nil {
		logr.Fatal("failed to listen", zap.Error(err))
	}

	server := grpcutil.NewServer(logr)

	notificationpb.RegisterNotificationServiceServer(
		server,
		controller.NewNotificationController(),
	)

	logr.Info("notification service running", zap.String("port", cfg.GRPC.Port))

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
