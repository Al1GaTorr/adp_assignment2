package worker

import (
	"assignment2/internal/store"
	"log"
	"time"
)

type Monitor struct {
	store    *store.TaskStore
	interval time.Duration
	stopChan chan struct{}
}

func NewMonitor(store *store.TaskStore, interval time.Duration) *Monitor {
	return &Monitor{
		store:    store,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

func (m *Monitor) Start() {
	go m.run()
}

func (m *Monitor) run() {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.logStats()
		case <-m.stopChan:
			return
		}
	}
}

func (m *Monitor) logStats() {
	tasks := m.store.GetAllTasks()
	statusCounts := make(map[string]int)

	for _, task := range tasks {
		statusCounts[task.Status]++
	}

	log.Printf("Task Status Summary: %v", statusCounts)
}

func (m *Monitor) Stop() {
	close(m.stopChan)
}
