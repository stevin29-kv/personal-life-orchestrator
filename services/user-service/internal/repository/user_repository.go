package repository

import (
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"

	repoerrors "github.com/stevin29-kv/personal-life-orchestrator/pkg/errors"
	"github.com/stevin29-kv/personal-life-orchestrator/services/user-service/internal/model"
)

// UserRepository handles database operations for users
type UserRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB, logger *zap.Logger) *UserRepository {
	return &UserRepository{
		db:     db,
		logger: logger,
	}
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(user *model.User) error {
	r.logger.Info("creating user", zap.String("user_id", user.ID), zap.String("email", user.Email))

	// Check if email already exists
	var existingUser model.User
	if err := r.db.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
		r.logger.Warn("email already exists", zap.String("email", user.Email))
		return ErrEmailExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		r.logger.Error("failed to check email existence", zap.Error(err))
		return err
	}

	if err := r.db.Create(user).Error; err != nil {
		r.logger.Error("failed to create user", zap.Error(err), zap.String("user_id", user.ID))
		return err
	}

	r.logger.Info("user created successfully", zap.String("user_id", user.ID))
	return nil
}

// GetUser retrieves a user by ID
func (r *UserRepository) GetUser(id string) (*model.User, error) {
	r.logger.Debug("getting user", zap.String("user_id", id))

	var user model.User
	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("user not found", zap.String("user_id", id))
			return nil, ErrUserNotFound
		}
		r.logger.Error("failed to get user", zap.Error(err), zap.String("user_id", id))
		return nil, err
	}

	return &user, nil
}

// GetUserByEmail retrieves a user by email
func (r *UserRepository) GetUserByEmail(email string) (*model.User, error) {
	r.logger.Debug("getting user by email", zap.String("email", email))

	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("user not found by email", zap.String("email", email))
			return nil, ErrUserNotFound
		}
		r.logger.Error("failed to get user by email", zap.Error(err), zap.String("email", email))
		return nil, err
	}

	return &user, nil
}

// SavePreferences saves user preferences
func (r *UserRepository) SavePreferences(prefs *model.UserPreferences) error {
	r.logger.Info("saving user preferences", zap.String("user_id", prefs.UserID))

	// Verify user exists
	var user model.User
	if err := r.db.First(&user, "id = ?", prefs.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("user not found when saving preferences", zap.String("user_id", prefs.UserID))
			return ErrUserNotFound
		}
		r.logger.Error("failed to verify user exists", zap.Error(err), zap.String("user_id", prefs.UserID))
		return err
	}

	// Use Save which will insert or update
	if err := r.db.Save(prefs).Error; err != nil {
		r.logger.Error("failed to save preferences", zap.Error(err), zap.String("user_id", prefs.UserID))
		return err
	}

	r.logger.Info("preferences saved successfully", zap.String("user_id", prefs.UserID))
	return nil
}

// GetPreferences retrieves user preferences
func (r *UserRepository) GetPreferences(userID string) (*model.UserPreferences, error) {
	r.logger.Debug("getting user preferences", zap.String("user_id", userID))

	var prefs model.UserPreferences
	if err := r.db.First(&prefs, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Return default preferences if none exist
			// 2 = NORMAL_ENERGY (matches proto/common/common.proto EnergyLevel enum)
			r.logger.Debug("preferences not found, returning defaults", zap.String("user_id", userID))
			return &model.UserPreferences{
				UserID:            userID,
				WorkingHoursStart: 9,
				WorkingHoursEnd:   17,
				PreferredEnergy:   2, // NORMAL_ENERGY
			}, nil
		}
		r.logger.Error("failed to get preferences", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}

	return &prefs, nil
}

// Errors
var (
	ErrUserNotFound = &repoerrors.Error{Message: "user not found"}
	ErrEmailExists  = &repoerrors.Error{Message: "email already exists"}
)
