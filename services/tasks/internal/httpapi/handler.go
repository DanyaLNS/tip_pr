package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"tasks/internal/jobs"
	"tasks/internal/publisher"
)

type Handler struct {
	publisher *publisher.JobPublisher
}

type ProcessTaskRequest struct {
	TaskID string `json:"task_id"`
}

type ProcessTaskResponse struct {
	Status    string `json:"status"`
	TaskID    string `json:"task_id"`
	MessageID string `json:"message_id"`
}

func NewHandler(publisher *publisher.JobPublisher) *Handler {
	return &Handler{
		publisher: publisher,
	}
}

func (h *Handler) ProcessTaskJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	var req ProcessTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "bad json",
		})
		return
	}

	req.TaskID = strings.TrimSpace(req.TaskID)
	if req.TaskID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "task_id is required",
		})
		return
	}

	messageID, err := randomID()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to generate message id",
		})
		return
	}

	job := jobs.TaskJob{
		Job:       "process_task",
		TaskID:    req.TaskID,
		Attempt:   1,
		MessageID: messageID,
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := h.publisher.PublishJob(ctx, job); err != nil {
		log.Printf("publish job failed task_id=%s message_id=%s error=%v", job.TaskID, job.MessageID, err)

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "failed to publish job",
		})
		return
	}

	log.Printf("published job=%s task_id=%s attempt=%d message_id=%s", job.Job, job.TaskID, job.Attempt, job.MessageID)

	writeJSON(w, http.StatusAccepted, ProcessTaskResponse{
		Status:    "accepted",
		TaskID:    job.TaskID,
		MessageID: job.MessageID,
	})
}

func randomID() (string, error) {
	buf := make([]byte, 16)

	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(data)
}
