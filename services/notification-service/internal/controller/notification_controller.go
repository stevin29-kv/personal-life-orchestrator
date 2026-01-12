package controller

import (
	"context"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	notificationpb "github.com/stevin29-kv/personal-life-orchestrator/gen/notification"
)

// NotificationController handles gRPC requests for notification operations
type NotificationController struct {
	notificationpb.UnimplementedNotificationServiceServer
	// TODO: Add service dependency
}

// NewNotificationController creates a new NotificationController instance
func NewNotificationController() *NotificationController {
	return &NotificationController{}
}

// ScheduleReminder schedules a reminder notification
func (c *NotificationController) ScheduleReminder(ctx context.Context, req *notificationpb.ScheduleReminderRequest) (*commonpb.Empty, error) {
	// TODO: Implement business logic
	return &commonpb.Empty{}, nil
}
