package main

import (
	"log"

	"github.com/stevin29-kv/personal-life-orchestrator/pkg/config"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/database"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"
	"github.com/stevin29-kv/personal-life-orchestrator/pkg/logger"

	calendarpb "github.com/stevin29-kv/personal-life-orchestrator/gen/calendar"
	"github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/controller"
	"github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/model"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load("calendar-service")

	logger.Init(cfg.ServiceName, cfg.Environment)
	logr := logger.L()

	// Initialize database
	db, err := database.InitDB(&cfg.DB, logr, &model.CalendarEvent{})
	if err != nil {
		logr.Fatal("failed to initialize database", zap.Error(err))
	}

	lis, err := grpcutil.Listen(cfg.GRPC.Port)
	if err != nil {
		logr.Fatal("failed to listen", zap.Error(err))
	}

	server := grpcutil.NewServer(logr)

	calendarpb.RegisterCalendarServiceServer(
		server,
		controller.NewCalendarController(db, logr),
	)

	logr.Info("calendar service running", zap.String("port", cfg.GRPC.Port))

	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
