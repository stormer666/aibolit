package main

import (
	"aibolit/internal/config"
	"aibolit/internal/handler"
	"aibolit/internal/repository"
	"aibolit/internal/service"
	"log"
	"net/http"
	"path/filepath"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	db, err := repository.Open(cfg.DbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	path := filepath.Join("migrations", "001_init.sql")
	if err := repository.Migrate(db, path); err != nil {
		log.Fatal(err)
	}
	repo := repository.NewScheduleRepository(db)
	scheduleService := service.NewScheduleService(repo, cfg.NextTakingsMinutes)
	scheduleHandler := handler.NewScheduleHandler(scheduleService)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /schedule", scheduleHandler.PostSchedule)
	mux.HandleFunc("GET /schedule", scheduleHandler.GetSchedule)
	mux.HandleFunc("GET /schedules", scheduleHandler.GetSchedules)
	mux.HandleFunc("GET /next_takings", scheduleHandler.GetNextTakings)

	err = http.ListenAndServe(":"+cfg.Port, mux)
	if err != nil {
		log.Fatal(err)
	}
}
