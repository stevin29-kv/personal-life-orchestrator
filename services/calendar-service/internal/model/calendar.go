package model

import "time"

// CalendarEvent represents the core calendar event entity
type CalendarEvent struct {
	ID        string    `gorm:"primaryKey;type:text"`
	UserID    string    `gorm:"not null;type:text;index:idx_events_user_time"`
	StartUnix int64     `gorm:"not null;type:integer;index:idx_events_user_time"`
	EndUnix   int64     `gorm:"not null;type:integer;index:idx_events_user_time"`
	Type      int32     `gorm:"type:event_type;not null;default:'PERSONAL'"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName specifies the table name for GORM
func (CalendarEvent) TableName() string {
	return "calendar_events"
}

// TimeRange represents a time window
type TimeRange struct {
	StartUnix int64
	EndUnix   int64
}

// Overlaps checks if this event overlaps with a time range
func (e *CalendarEvent) Overlaps(start, end int64) bool {
	return e.StartUnix < end && e.EndUnix > start
}
