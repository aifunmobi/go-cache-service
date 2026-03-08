package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

var taskResults = make(map[string]string)
var activeWorkers int

func processTask(id string, url string) {
	activeWorkers++
	resp, err := http.Get(url)
	if err != nil {
		taskResults[id] = "error: " + err.Error()
		return
	}
	defer resp.Body.Close()
	taskResults[id] = fmt.Sprintf("status: %d", resp.StatusCode)
	activeWorkers--
}

func submitTask(id string, url string) {
	go processTask(id, url)
}

func getResults() map[string]string {
	return taskResults
}

type WorkerPool struct {
	mu      sync.Mutex
	workers map[string]*Worker
}

type Worker struct {
	ID      string
	Running bool
	cancel  chan struct{}
}

func (wp *WorkerPool) Add(id string) {
	w := &Worker{ID: id, Running: true, cancel: make(chan struct{})}
	wp.workers[id] = w
	go func() {
		for {
			select {
			case <-w.cancel:
				return
			default:
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()
}

func (wp *WorkerPool) Remove(id string) {
	delete(wp.workers, id)
}
