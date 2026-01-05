package store

import (
	"assignment2/internal/model"
	"strconv"
	"sync"
)

type Repository[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

func NewRepository[K comparable, V any]() *Repository[K, V] {
	return &Repository[K, V]{
		data: make(map[K]V),
	}
}

func (r *Repository[K, V]) Set(key K, value V) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[key] = value
}

func (r *Repository[K, V]) Get(key K) (V, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	val, ok := r.data[key]
	return val, ok
}

func (r *Repository[K, V]) GetAll() []V {
	r.mu.RLock()
	defer r.mu.RUnlock()
	values := make([]V, 0, len(r.data))
	for _, v := range r.data {
		values = append(values, v)
	}
	return values
}

type TaskStore struct {
	repo      *Repository[string, *model.Task]
	mu        sync.Mutex
	idCounter int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		repo:      NewRepository[string, *model.Task](),
		idCounter: 0,
	}
}

func (ts *TaskStore) CreateTask(payload string) *model.Task {
	ts.mu.Lock()
	ts.idCounter++
	id := strconv.Itoa(ts.idCounter) // Fix: No more rune+48 bug
	ts.mu.Unlock()

	task := &model.Task{
		ID:      id,
		Payload: payload,
		Status:  "PENDING",
	}

	ts.repo.Set(id, task)
	return task
}

func (ts *TaskStore) GetStats() model.Stats {
	var s model.Stats
	tasks := ts.repo.GetAll()

	s.Submitted = len(tasks)
	for _, t := range tasks {
		if t.Status == "PROCESSING" {
			s.InProgress++
		} else if t.Status == "DONE" {
			s.Completed++
		}
	}
	return s
}

// Ensure these exist for the handler
func (ts *TaskStore) GetTask(id string) (*model.Task, bool) { return ts.repo.Get(id) }
func (ts *TaskStore) GetAllTasks() []*model.Task            { return ts.repo.GetAll() }
func (ts *TaskStore) UpdateStatus(id string, status string) {
	if task, ok := ts.repo.Get(id); ok {
		task.Status = status
	}
}
