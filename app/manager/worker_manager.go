package manager

import (
	"sync"
)

type WorkerManager struct {
	wg        sync.WaitGroup
	errorChan chan error
}

func NewWorkerManager() *WorkerManager {
	return &WorkerManager{
		errorChan: make(chan error, 100),
	}
}

func (wm *WorkerManager) StartWorkers(count int, workerFunc func() error) {
	wm.wg.Add(count)
	for i := 0; i < count; i++ {
		go func() {
			defer wm.wg.Done()
			if err := workerFunc(); err != nil {
				wm.errorChan <- err
			}
		}()
	}
}

func (wm *WorkerManager) WaitAll() {
	wm.wg.Wait()
	close(wm.errorChan)
}

func (wm *WorkerManager) Errors() <-chan error {
	return wm.errorChan
}
