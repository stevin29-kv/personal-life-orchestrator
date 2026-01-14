package service

import "github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/model"

// CalendarServiceInterface defines the contract for calendar service operations
type CalendarServiceInterface interface {
	CreateEvent(userID string, startUnix, endUnix int64, eventType int32) (*model.CalendarEvent, error)
	GetFreeSlots(userID string, windowStart, windowEnd int64) ([]*model.TimeRange, error)
}
