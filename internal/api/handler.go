package api

import (
	"assignment2/internal/queue"
	"assignment2/internal/store"
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct {
	store *store.TaskStore
	queue *queue.Queue[string]
}

func NewHandler(s *store.TaskStore, q *queue.Queue[string]) http.Handler {
	mux := http.NewServeMux()
	h := &Handler{store: s, queue: q}

	mux.HandleFunc("/tasks", h.handleTasks)
	mux.HandleFunc("/tasks/", h.handleTaskByID)
	mux.HandleFunc("/stats", h.handleStats)

	return mux
}

func (h *Handler) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var req struct {
			Payload string `json:"payload"`
		}
		json.NewDecoder(r.Body).Decode(&req)

		task := h.store.CreateTask(req.Payload)
		h.queue.Enqueue(task.ID)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
		return
	}
	json.NewEncoder(w).Encode(h.store.GetAllTasks())
}

func (h *Handler) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/tasks/")
	task, ok := h.store.GetTask(id)
	if !ok {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(task)
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(h.store.GetStats())
}
