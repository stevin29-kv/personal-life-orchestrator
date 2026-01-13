package service

import (
	"context"
	"sort"
	"time"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	prioritypb "github.com/stevin29-kv/personal-life-orchestrator/gen/priority"
	taskpb "github.com/stevin29-kv/personal-life-orchestrator/gen/task"
	calendarpb "github.com/stevin29-kv/personal-life-orchestrator/gen/calendar"
	userpb "github.com/stevin29-kv/personal-life-orchestrator/gen/user"
	grpcutil "github.com/stevin29-kv/personal-life-orchestrator/pkg/grpc"
)

// PriorityService contains business logic for priority operations
type PriorityService struct {
	taskClient     taskpb.TaskServiceClient
	calendarClient calendarpb.CalendarServiceClient
	userClient     userpb.UserServiceClient
}

// NewPriorityService creates a new priority service
func NewPriorityService(taskAddr, calendarAddr, userAddr string) (PriorityServiceInterface, error) {
	// Connect to Task Service
	taskConn, err := grpcutil.Dial(taskAddr)
	if err != nil {
		return nil, err
	}
	
	// Connect to Calendar Service
	calendarConn, err := grpcutil.Dial(calendarAddr)
	if err != nil {
		taskConn.Close()
		return nil, err
	}
	
	// Connect to User Service
	userConn, err := grpcutil.Dial(userAddr)
	if err != nil {
		taskConn.Close()
		calendarConn.Close()
		return nil, err
	}
	
	return &PriorityService{
		taskClient:     taskpb.NewTaskServiceClient(taskConn),
		calendarClient: calendarpb.NewCalendarServiceClient(calendarConn),
		userClient:     userpb.NewUserServiceClient(userConn),
	}, nil
}

// GetTodayPlan returns the action plan for today
func (s *PriorityService) GetTodayPlan(ctx context.Context, userID string) (*prioritypb.ActionPlan, error) {
	// Get today's time window (start and end of day in user's timezone)
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := todayStart.Add(24 * time.Hour)
	
	// Fetch data from other services
	tasks, err := s.taskClient.ListPendingTasks(ctx, &taskpb.ListPendingTasksRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	
	freeSlots, err := s.calendarClient.GetFreeSlots(ctx, &calendarpb.GetFreeSlotsRequest{
		UserId: userID,
		Window: &commonpb.TimeRange{
			StartUnix: todayStart.Unix(),
			EndUnix:   todayEnd.Unix(),
		},
	})
	if err != nil {
		return nil, err
	}
	
	prefs, err := s.userClient.GetPreferences(ctx, &userpb.GetPreferencesRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	
	// Score and rank actions
	actions := s.scoreAndRankTasks(tasks.Tasks, freeSlots.Slots, prefs, todayStart.Unix())
	
	return &prioritypb.ActionPlan{
		Actions: actions,
	}, nil
}

// GetNextAction returns the next recommended action
func (s *PriorityService) GetNextAction(ctx context.Context, userID string, currentEnergy commonpb.EnergyLevel, availableMinutes int32) (*prioritypb.Action, error) {
	plan, err := s.GetTodayPlan(ctx, userID)
	if err != nil {
		return nil, err
	}
	
	// Filter actions that fit in available time and match energy
	for _, action := range plan.Actions {
		if int32(action.EstimatedMinutes) <= availableMinutes {
			// Simple energy matching (can be enhanced)
			if s.matchesEnergy(action.Effort, currentEnergy) {
				return action, nil
			}
		}
	}
	
	// If no perfect match, return first action that fits time
	for _, action := range plan.Actions {
		if int32(action.EstimatedMinutes) <= availableMinutes {
			return action, nil
		}
	}
	
	// Return first action if nothing fits
	if len(plan.Actions) > 0 {
		return plan.Actions[0], nil
	}
	
	return nil, nil
}

// scoreAndRankTasks scores tasks and converts them to actions
func (s *PriorityService) scoreAndRankTasks(tasks []*taskpb.Task, freeSlots []*calendarpb.FreeSlot, prefs *userpb.UserPreferences, todayStart int64) []*prioritypb.Action {
	type scoredAction struct {
		action *prioritypb.Action
		score  float64
	}
	
	var scored []scoredAction
	now := time.Now().Unix()
	
	for _, task := range tasks {
		action := &prioritypb.Action{
			SourceId:        task.Id,
			Type:            prioritypb.ActionType_TASK,
			Title:           task.Title,
			Effort:          task.Effort,
			EstimatedMinutes: s.estimateTaskMinutes(task.Effort),
			Score:           0,
		}
		
		// Calculate score
		score := s.calculateScore(task, freeSlots, prefs, now, todayStart)
		action.Score = score
		
		scored = append(scored, scoredAction{
			action: action,
			score:  score,
		})
	}
	
	// Sort by score (highest first)
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})
	
	// Convert to actions
	actions := make([]*prioritypb.Action, len(scored))
	for i, s := range scored {
		actions[i] = s.action
	}
	
	return actions
}

// calculateScore implements Phase 1 scoring logic
func (s *PriorityService) calculateScore(task *taskpb.Task, freeSlots []*calendarpb.FreeSlot, prefs *userpb.UserPreferences, now, todayStart int64) float64 {
	score := 0.0
	
	// 1. Urgency (due date proximity) - 40% weight
	if task.DueAtUnix > 0 {
		hoursUntilDue := float64(task.DueAtUnix-now) / 3600.0
		if hoursUntilDue <= 0 {
			score += 0.4 * 1.0 // Overdue, max urgency
		} else if hoursUntilDue <= 24 {
			score += 0.4 * (1.0 - hoursUntilDue/24.0) // Due today
		} else if hoursUntilDue <= 72 {
			score += 0.4 * 0.5 * (1.0 - (hoursUntilDue-24)/48.0) // Due in 3 days
		} else {
			score += 0.1 // Not urgent
		}
	} else {
		score += 0.1 // No due date, low urgency
	}
	
	// 2. Time fit (fits into a free slot) - 30% weight
	estimatedMinutes := s.estimateTaskMinutes(task.Effort)
	estimatedSeconds := int64(estimatedMinutes * 60)
	
	fitsInSlot := false
	for _, slot := range freeSlots {
		slotDuration := slot.EndUnix - slot.StartUnix
		if slotDuration >= estimatedSeconds {
			fitsInSlot = true
			break
		}
	}
	
	if fitsInSlot {
		score += 0.3
	} else {
		score += 0.05 // Doesn't fit, low priority
	}
	
	// 3. Energy match (optional) - 20% weight
	energyMatch := s.matchesEnergy(task.Effort, prefs.PreferredEnergy)
	if energyMatch {
		score += 0.2
	}
	
	// 4. Effort (lighter tasks get bonus) - 10% weight
	// Lower effort = higher score
	effortBonus := (3.0 - float64(task.Effort)) / 3.0 * 0.1
	score += effortBonus
	
	return score
}

// estimateTaskMinutes estimates task duration based on effort
func (s *PriorityService) estimateTaskMinutes(effort commonpb.EffortLevel) int32 {
	switch effort {
	case commonpb.EffortLevel_LOW_EFFORT:
		return 15
	case commonpb.EffortLevel_MEDIUM_EFFORT:
		return 30
	case commonpb.EffortLevel_HIGH_EFFORT:
		return 60
	default:
		return 30
	}
}

// matchesEnergy checks if task effort matches user's energy level
func (s *PriorityService) matchesEnergy(effort commonpb.EffortLevel, energy commonpb.EnergyLevel) bool {
	// Simple matching: high energy for high effort, low energy for low effort
	if energy == commonpb.EnergyLevel_HIGH_ENERGY {
		return effort == commonpb.EffortLevel_HIGH_EFFORT || effort == commonpb.EffortLevel_MEDIUM_EFFORT
	}
	if energy == commonpb.EnergyLevel_LOW_ENERGY {
		return effort == commonpb.EffortLevel_LOW_EFFORT
	}
	// Normal energy matches medium effort best
	return effort == commonpb.EffortLevel_MEDIUM_EFFORT
}
