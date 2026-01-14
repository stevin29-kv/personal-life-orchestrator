package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/model"
	"github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/repository"
)

// CalendarService contains business logic for calendar operations
type CalendarService struct {
	repo repository.CalendarRepositoryInterface
}

// NewCalendarService creates a new calendar service
func NewCalendarService(repo repository.CalendarRepositoryInterface) CalendarServiceInterface {
	return &CalendarService{
		repo: repo,
	}
}

// CreateEvent creates a new calendar event
func (s *CalendarService) CreateEvent(userID string, startUnix, endUnix int64, eventType int32) (*model.CalendarEvent, error) {
	if startUnix >= endUnix {
		return nil, ErrInvalidTimeRange
	}
	
	event := &model.CalendarEvent{
		ID:        uuid.New().String(),
		UserID:    userID,
		StartUnix: startUnix,
		EndUnix:   endUnix,
		Type:      eventType,
		CreatedAt: time.Now(),
	}
	
	if err := s.repo.CreateEvent(event); err != nil {
		return nil, err
	}
	
	return event, nil
}

// GetFreeSlots gets available time slots within a window
func (s *CalendarService) GetFreeSlots(userID string, windowStart, windowEnd int64) ([]*model.TimeRange, error) {
	return s.repo.GetFreeSlots(userID, windowStart, windowEnd)
}

// Errors
var (
	ErrInvalidTimeRange = &ServiceError{Message: "start time must be before end time"}
)

type ServiceError struct {
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
