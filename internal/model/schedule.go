package model

type Schedule struct {
	ID         int    `json:"id"`
	UserID     string `json:"user_id"`
	PillName   string `json:"pill_name"`
	Regularity int    `json:"regularity"`
	Duration   int    `json:"duration"`
	StartDate  string `json:"start_date"`
}

type ScheduleDetails struct {
	Schedule Schedule `json:"schedule"`
	Takings  []int    `json:"takings"`
}

type NextTaking struct {
	PillName   string `json:"pill_name"`
	TakingTime int    `json:"taking_time"`
}
