package httpapi

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"tasks/internal/publisher"
	"tasks/internal/service"
)

type Handler struct {
	service   *service.TaskService
	publisher *publisher.TaskPublisher
}

func NewHandler(service *service.TaskService, publisher *publisher.TaskPublisher) *Handler {
	return &Handler{
		service:   service,
		publisher: publisher,
	}
}

func (h *Handler) Tasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.ListTasks(w, r)
	case http.MethodPost:
		h.CreateTask(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.service.ListTasks()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	_ = json.NewEncoder(w).Encode(tasks)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input service.CreateTaskInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	task := h.service.CreateTask(input)

	requestID := r.Header.Get("X-Request-ID")

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := h.publisher.PublishTaskCreated(ctx, task.ID, requestID); err != nil {
		log.Printf("publish task.created failed task_id=%s error=%v", task.ID, err)
	} else {
		log.Printf("published task.created task_id=%s request_id=%s", task.ID, requestID)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(task)
}
