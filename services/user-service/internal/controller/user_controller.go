package controller

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	userpb "github.com/stevin29-kv/personal-life-orchestrator/gen/user"
	"github.com/stevin29-kv/personal-life-orchestrator/services/user-service/internal/repository"
	"github.com/stevin29-kv/personal-life-orchestrator/services/user-service/internal/service"
)

// UserController handles gRPC requests for user operations
type UserController struct {
	userpb.UnimplementedUserServiceServer
	userService service.UserServiceInterface
}

// NewUserController creates a new UserController instance
func NewUserController(db *gorm.DB, logger *zap.Logger) *UserController {
	repo := repository.NewUserRepository(db, logger)
	userService := service.NewUserService(repo)

	return &UserController{
		userService: userService,
	}
}

// CreateUser creates a new user
func (c *UserController) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.User, error) {
	user, err := c.userService.CreateUser(req.Email, req.Timezone)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &userpb.User{
		Id:       user.ID,
		Email:    user.Email,
		Timezone: user.Timezone,
	}, nil
}

// GetUser retrieves a user by ID
func (c *UserController) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.User, error) {
	user, err := c.userService.GetUser(req.UserId)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &userpb.User{
		Id:       user.ID,
		Email:    user.Email,
		Timezone: user.Timezone,
	}, nil
}

// GetPreferences retrieves user preferences
func (c *UserController) GetPreferences(ctx context.Context, req *userpb.GetPreferencesRequest) (*userpb.UserPreferences, error) {
	prefs, err := c.userService.GetPreferences(req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	// Convert integer energy level to proto enum
	// PreferredEnergy is stored as integer matching proto/common/common.proto EnergyLevel enum
	energyLevel := commonpb.EnergyLevel(prefs.PreferredEnergy)

	return &userpb.UserPreferences{
		UserId: req.UserId,
		WorkingHours: &userpb.WorkingHours{
			StartHour: prefs.WorkingHoursStart,
			EndHour:   prefs.WorkingHoursEnd,
		},
		PreferredEnergy: energyLevel,
		Notifications:   &userpb.NotificationPreference{}, // Empty for Phase 1
	}, nil
}
