package handler

import (
	"aibolit/internal/model"
	"aibolit/internal/service"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type ScheduleHandler struct {
	service *service.ScheduleService
}

func NewScheduleHandler(service *service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{
		service: service,
	}
}

func (s *ScheduleHandler) PostSchedule(res http.ResponseWriter, req *http.Request) {

	var schedule model.Schedule

	if err := json.NewDecoder(req.Body).Decode(&schedule); err != nil {
		http.Error(res, "JSON decoding failed", http.StatusBadRequest)
		return
	}

	id, err := s.service.Create(schedule)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			http.Error(res, "invalid input", http.StatusBadRequest)
			return
		}
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-type", "application/json")
	res.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(res).Encode(id); err != nil {
		log.Println("JSON encoding failed", err)
		return
	}

}

func (s *ScheduleHandler) GetSchedules(res http.ResponseWriter, req *http.Request) {
	userID := req.URL.Query().Get("user_id")

	output, err := s.service.GetSchedules(userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			http.Error(res, "invalid input", http.StatusBadRequest)
			return
		}
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-type", "application/json")
	res.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(res).Encode(output); err != nil {
		log.Println("JSON encoding failed", err)
		return
	}
}

func (s *ScheduleHandler) GetSchedule(res http.ResponseWriter, req *http.Request) {
	userID := req.URL.Query().Get("user_id")
	scheduleIDStr := req.URL.Query().Get("schedule_id")

	scheduleID, err := strconv.Atoi(scheduleIDStr)
	if err != nil {
		http.Error(res, "invalid schedule_id", http.StatusBadRequest)
		return
	}

	output, err := s.service.GetSchedule(userID, scheduleID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			http.Error(res, "invalid input", http.StatusBadRequest)
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(res, "schedule not found", http.StatusNotFound)
			return
		}
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-type", "application/json")
	res.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(res).Encode(output); err != nil {
		log.Println("JSON encoding failed", err)
		return
	}
}

func (s *ScheduleHandler) GetNextTakings(res http.ResponseWriter, req *http.Request) {
	userID := req.URL.Query().Get("user_id")

	output, err := s.service.GetNextTakings(userID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			http.Error(res, "invalid input", http.StatusBadRequest)
			return
		}
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-type", "application/json")
	res.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(res).Encode(output); err != nil {
		log.Println("JSON encoding failed", err)
		return
	}
}
