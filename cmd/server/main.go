package main

import (
	"log"
	"net/http"

	"go.uber.org/zap"
	"pr3/internal/httpapi"
	"pr3/internal/student"
	applogger "pr3/pkg/logger"
)

func main() {
	logger, err := applogger.New()
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()

	repo := student.NewRepo()
	handler := httpapi.NewHandler(repo, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/students/", handler.GetStudentByID)

	rootHandler := httpapi.LoggingMiddleware(logger, mux)

	logger.Info("server is starting",
		zap.String("addr", ":8080"),
	)

	if err := http.ListenAndServe(":8080", rootHandler); err != nil {
		logger.Fatal("server failed",
			zap.Error(err),
		)
	}
}
