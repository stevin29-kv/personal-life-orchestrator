package repository

import (
	"sort"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/stevin29-kv/personal-life-orchestrator/services/calendar-service/internal/model"
)

// CalendarRepository handles database operations for calendar events
type CalendarRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewCalendarRepository creates a new calendar repository
func NewCalendarRepository(db *gorm.DB, logger *zap.Logger) *CalendarRepository {
	return &CalendarRepository{
		db:     db,
		logger: logger,
	}
}

// CreateEvent creates a new calendar event
func (r *CalendarRepository) CreateEvent(event *model.CalendarEvent) error {
	r.logger.Info("creating calendar event", zap.String("event_id", event.ID), zap.String("user_id", event.UserID))
	
	if err := r.db.Create(event).Error; err != nil {
		r.logger.Error("failed to create event", zap.Error(err), zap.String("event_id", event.ID))
		return err
	}

	r.logger.Info("calendar event created successfully", zap.String("event_id", event.ID))
	return nil
}

// GetFreeSlots calculates free time slots within a time range
func (r *CalendarRepository) GetFreeSlots(userID string, windowStart, windowEnd int64) ([]*model.TimeRange, error) {
	r.logger.Debug("getting free slots", zap.String("user_id", userID), zap.Int64("window_start", windowStart), zap.Int64("window_end", windowEnd))
	
	// Query events that overlap with the window
	var events []*model.CalendarEvent
	if err := r.db.Where("user_id = ? AND start_unix < ? AND end_unix > ?", 
		userID, windowEnd, windowStart).
		Order("start_unix ASC").
		Find(&events).Error; err != nil {
		r.logger.Error("failed to query events", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}
	
	if len(events) == 0 {
		// No events, entire window is free
		r.logger.Debug("no events found, entire window is free", zap.String("user_id", userID))
		return []*model.TimeRange{
			{StartUnix: windowStart, EndUnix: windowEnd},
		}, nil
	}
	
	// Sort by start time (should already be sorted by query, but ensure it)
	sort.Slice(events, func(i, j int) bool {
		return events[i].StartUnix < events[j].StartUnix
	})
	
	var freeSlots []*model.TimeRange
	currentStart := windowStart
	
	for _, event := range events {
		// Skip events outside the window
		if event.EndUnix <= windowStart || event.StartUnix >= windowEnd {
			continue
		}
		
		// If there's a gap before this event, it's a free slot
		if event.StartUnix > currentStart {
			freeSlots = append(freeSlots, &model.TimeRange{
				StartUnix: currentStart,
				EndUnix:   event.StartUnix,
			})
		}
		
		// Move current start to after this event
		if event.EndUnix > currentStart {
			currentStart = event.EndUnix
		}
	}
	
	// Add remaining time after last event
	if currentStart < windowEnd {
		freeSlots = append(freeSlots, &model.TimeRange{
			StartUnix: currentStart,
			EndUnix:   windowEnd,
		})
	}
	
	r.logger.Debug("calculated free slots", zap.String("user_id", userID), zap.Int("slot_count", len(freeSlots)))
	return freeSlots, nil
}
