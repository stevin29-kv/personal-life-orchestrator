package model

import "time"

// User represents the core user entity
type User struct {
	ID        string    `gorm:"primaryKey;type:text"`
	Email     string    `gorm:"uniqueIndex;not null;type:text"`
	Timezone  string    `gorm:"not null;default:'UTC';type:text"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName specifies the table name for GORM
func (User) TableName() string {
	return "users"
}

// UserPreferences represents user preferences
// PreferredEnergy uses integer values matching proto/common/common.proto EnergyLevel enum:
// 0: ENERGY_UNSPECIFIED, 1: LOW_ENERGY, 2: NORMAL_ENERGY, 3: HIGH_ENERGY
type UserPreferences struct {
	UserID            string    `gorm:"primaryKey;type:text;references:users(id);onDelete:CASCADE"`
	WorkingHoursStart int32     `gorm:"default:9"`
	WorkingHoursEnd   int32     `gorm:"default:17"`
	PreferredEnergy   int32     `gorm:"type:energy_level;default:'NORMAL_ENERGY'"`
	CreatedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// TableName specifies the table name for GORM
func (UserPreferences) TableName() string {
	return "user_preferences"
}
