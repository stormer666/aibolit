package service

import (
	"aibolit/internal/model"
	"aibolit/internal/repository"
	"errors"
	"math"
	"strings"
	"time"
)

type ScheduleService struct {
	repo               *repository.ScheduleRepository
	nextTakingsMinutes int
}

var ErrInvalidInput = errors.New("invalid amount")

func NewScheduleService(repo *repository.ScheduleRepository, nextTakingsMinutes int) *ScheduleService {
	return &ScheduleService{
		repo:               repo,
		nextTakingsMinutes: nextTakingsMinutes,
	}
}

func (s *ScheduleService) Create(schedule model.Schedule) (int, error) {
	if err := validateSchedule(schedule); err != nil {
		return 0, err
	}
	schedule.StartDate = time.Now().Format("2006-01-02")
	return s.repo.Create(schedule)
}

func (s *ScheduleService) GetSchedules(userID string) ([]int, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidInput
	}
	ids, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *ScheduleService) GetSchedule(userID string, scheduleID int) (model.ScheduleDetails, error) {
	if strings.TrimSpace(userID) == "" {
		return model.ScheduleDetails{}, ErrInvalidInput
	}
	if scheduleID <= 0 {
		return model.ScheduleDetails{}, ErrInvalidInput
	}

	schedule, err := s.repo.GetByID(userID, scheduleID)
	if err != nil {
		return model.ScheduleDetails{}, err
	}

	takingTime := calculateTakings(schedule.Regularity)

	output := model.ScheduleDetails{
		Schedule: schedule,
		Takings:  takingTime,
	}

	return output, nil
}

func validateSchedule(schedule model.Schedule) error {
	switch {
	case strings.TrimSpace(schedule.UserID) == "":
		return ErrInvalidInput

	case strings.TrimSpace(schedule.PillName) == "":
		return ErrInvalidInput

	case schedule.Regularity <= 0 || schedule.Regularity > 15:
		return ErrInvalidInput
	case schedule.Duration < 0:
		return ErrInvalidInput
	}

	return nil
}

func roundUpTo15(minutes float64) int {
	minutes /= 15
	output := math.Ceil(minutes) * 15
	return int(output)
}

func calculateTakings(regularity int) []int {
	start := 480
	end := 1320
	var output []int

	if regularity == 1 {
		output = append(output, start)
		return output
	}

	interval := (float64(end) - float64(start)) / (float64(regularity) - 1)

	for i := 0; i < regularity; i++ {
		takingTime := float64(start) + (float64(i) * interval)
		result := roundUpTo15(takingTime)
		output = append(output, result)
	}
	return output
}
func (s *ScheduleService) GetNextTakings(userID string) ([]model.NextTaking, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidInput
	}

	schedules, err := s.repo.GetAllByUserID(userID)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	currentMinutes := (now.Hour() * 60) + now.Minute()

	endMinutes := currentMinutes + s.nextTakingsMinutes

	output := make([]model.NextTaking, 0)

	for _, v := range schedules {
		active, err := isScheduleActive(v, now)
		if err != nil {
			return nil, err
		}
		if !active {
			continue
		}
		takings := calculateTakings(v.Regularity)
		for _, i := range takings {
			if i >= currentMinutes && i <= endMinutes {
				nextTaking := model.NextTaking{
					PillName:   v.PillName,
					TakingTime: i,
				}
				output = append(output, nextTaking)
			}
		}
	}
	return output, nil
}

func isScheduleActive(schedule model.Schedule, now time.Time) (bool, error) {
	if schedule.Duration == 0 {
		return true, nil
	}

	startDate, err := time.ParseInLocation("2006-01-02", schedule.StartDate, now.Location())
	if err != nil {
		return false, err
	}

	endDate := startDate.AddDate(0, 0, schedule.Duration)

	return now.Before(endDate), nil
}
