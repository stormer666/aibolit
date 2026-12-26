package repository

import (
	"aibolit/internal/model"
	"database/sql"
)

type ScheduleRepository struct {
	db *sql.DB
}

func NewScheduleRepository(db *sql.DB) *ScheduleRepository {
	return &ScheduleRepository{
		db: db,
	}
}

func (s *ScheduleRepository) Create(schedule model.Schedule) (int, error) {
	query := "INSERT INTO schedules (user_id, pill_name, regularity, duration, start_date) VALUES(?,?,?,?,?)"
	result, err := s.db.Exec(query, schedule.UserID, schedule.PillName, schedule.Regularity, schedule.Duration, schedule.StartDate)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s *ScheduleRepository) GetByUserID(userID string) ([]int, error) {
	query := "SELECT id FROM schedules WHERE user_id = ?"
	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	numbers := make([]int, 0)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		numbers = append(numbers, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return numbers, nil
}

func (s *ScheduleRepository) GetByID(userID string, scheduleID int) (model.Schedule, error) {
	query := "SELECT id, user_id, pill_name, regularity, duration, start_date FROM schedules WHERE id = ? AND user_id = ?"
	row := s.db.QueryRow(query, scheduleID, userID)

	var schedule model.Schedule

	if err := row.Scan(&schedule.ID, &schedule.UserID, &schedule.PillName, &schedule.Regularity, &schedule.Duration, &schedule.StartDate); err != nil {
		return model.Schedule{}, err
	}

	return schedule, nil

}

func (s *ScheduleRepository) GetAllByUserID(userID string) ([]model.Schedule, error) {
	query := "SELECT id, user_id, pill_name, regularity, duration, start_date FROM schedules WHERE user_id = ?"
	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []model.Schedule
	for rows.Next() {
		var schedule model.Schedule
		if err := rows.Scan(&schedule.ID, &schedule.UserID, &schedule.PillName, &schedule.Regularity, &schedule.Duration, &schedule.StartDate); err != nil {
			return nil, err
		}
		schedules = append(schedules, schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return schedules, nil
}
