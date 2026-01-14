package controller

import (
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	notificationpb "github.com/stevin29-kv/personal-life-orchestrator/gen/notification"
	"github.com/stevin29-kv/personal-life-orchestrator/services/notification-service/internal/repository"
	"github.com/stevin29-kv/personal-life-orchestrator/services/notification-service/internal/service"
)

// NotificationController handles gRPC requests for notification operations
type NotificationController struct {
	notificationpb.UnimplementedNotificationServiceServer
	notificationService service.NotificationServiceInterface
}

// NewNotificationController creates a new NotificationController instance
func NewNotificationController(db *gorm.DB, logger *zap.Logger) *NotificationController {
	repo := repository.NewNotificationRepository(db, logger)
	notificationService := service.NewNotificationService(repo)

	return &NotificationController{
		notificationService: notificationService,
	}
}

// ScheduleReminder schedules a reminder notification
func (c *NotificationController) ScheduleReminder(ctx context.Context, req *notificationpb.ScheduleReminderRequest) (*commonpb.Empty, error) {
	// TODO: Implement business logic
	return &commonpb.Empty{}, nil
}
