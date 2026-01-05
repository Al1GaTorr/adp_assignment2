package worker

import (
	"assignment2/internal/queue"
	"assignment2/internal/store"
	"sync"
	"time"
)

type Pool struct {
	store       *store.TaskStore
	queue       *queue.Queue[string]
	workerCount int
	stopChan    chan struct{}
	wg          sync.WaitGroup
}

func NewPool(store *store.TaskStore, queue *queue.Queue[string], workerCount int) *Pool {
	return &Pool{
		store:       store,
		queue:       queue,
		workerCount: workerCount,
		stopChan:    make(chan struct{}),
	}
}

func (p *Pool) Start() {
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()
	for {
		select {
		case taskID := <-p.queue.Dequeue():
			p.store.UpdateStatus(taskID, "PROCESSING")
			time.Sleep(2 * time.Second)
			p.store.UpdateStatus(taskID, "DONE")
		case <-p.stopChan:
			return
		}
	}
}
func (p *Pool) Stop() {
	close(p.stopChan)
	p.wg.Wait()
}
