package main

import (
	"log"

	"github.com/stevin29-kv/personal-life-orchestrator/pkg/config"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/database"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/logger"

	notificationpb "github.com/stevin29-kv/personal-life-orchestrator/gen/notification"
	"github.com/stevin29-kv/personal-life-orchestrator/services/notification-service/internal/controller"
	"github.com/stevin29-kv/personal-life-orchestrator/services/notification-service/internal/model"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load("notification-service")

	logger.Init(cfg.ServiceName, cfg.Environment)
	logr := logger.L()

	// Initialize database (Phase 1: placeholder, will be used in Phase 2)
	db, err := database.InitDB(&cfg.DB, logr, &model.Notification{})
	if err != nil {
		logr.Fatal("failed to initialize database", zap.Error(err))
	}

	lis, err := grpcutil.Listen(cfg.GRPC.Port)
	if err != nil {
		logr.Fatal("failed to listen", zap.Error(err))
	}

	server := grpcutil.NewServer(logr)

	notificationpb.RegisterNotificationServiceServer(
		server,
		controller.NewNotificationController(db, logr),
	)

	logr.Info("notification service running", zap.String("port", cfg.GRPC.Port))

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
