package repository

import "github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/model"

// CalendarRepositoryInterface defines the contract for calendar repository operations
type CalendarRepositoryInterface interface {
	CreateEvent(event *model.CalendarEvent) error
	GetFreeSlots(userID string, windowStart, windowEnd int64) ([]*model.TimeRange, error)
}
