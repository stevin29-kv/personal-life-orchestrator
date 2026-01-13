package controller

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"

	calendarpb "github.com/stevin29-kv/personal-life-orchestrator/gen/calendar"
	"github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/repository"
	"github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/service"
)

// CalendarController handles gRPC requests for calendar operations
type CalendarController struct {
	calendarpb.UnimplementedCalendarServiceServer
	calendarService service.CalendarServiceInterface
}

// NewCalendarController creates a new CalendarController instance
func NewCalendarController(db *gorm.DB, logr *zap.Logger) *CalendarController {
	repo := repository.NewCalendarRepository(db, logr)
	calendarService := service.NewCalendarService(repo)

	return &CalendarController{
		calendarService: calendarService,
	}
}

// CreateEvent creates a new calendar event
func (c *CalendarController) CreateEvent(ctx context.Context, req *calendarpb.CreateEventRequest) (*calendarpb.CalendarEvent, error) {
	event, err := c.calendarService.CreateEvent(req.UserId, req.StartUnix, req.EndUnix, int32(req.Type))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &calendarpb.CalendarEvent{
		Id:        event.ID,
		UserId:    event.UserID,
		StartUnix: event.StartUnix,
		EndUnix:   event.EndUnix,
		Type:      calendarpb.EventType(event.Type),
	}, nil
}

// GetFreeSlots returns available time slots
func (c *CalendarController) GetFreeSlots(ctx context.Context, req *calendarpb.GetFreeSlotsRequest) (*calendarpb.FreeSlotList, error) {
	slots, err := c.calendarService.GetFreeSlots(req.UserId, req.Window.StartUnix, req.Window.EndUnix)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbSlots := make([]*calendarpb.FreeSlot, len(slots))
	for i, slot := range slots {
		pbSlots[i] = &calendarpb.FreeSlot{
			StartUnix: slot.StartUnix,
			EndUnix:   slot.EndUnix,
		}
	}

	return &calendarpb.FreeSlotList{
		Slots: pbSlots,
	}, nil
}
