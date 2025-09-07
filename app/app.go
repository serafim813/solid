package app

import (
	"fmt"
	"math/rand"
)

type App struct {
	notificationService NotificationService
	workerManager       WorkerManager
}

func NewApp(service NotificationService, manager WorkerManager) *App {
	return &App{
		notificationService: service,
		workerManager:       manager,
	}
}

func (a *App) Run() {
	connections := rand.Intn(100) + 1 // минимум 1 connection
	fmt.Printf("Starting %d workers...\n", connections)

	a.workerManager.StartWorkers(connections, a.notificationService.SendNotification)

	// Обработка ошибок в отдельной горутине
	go func() {
		for err := range a.workerManager.Errors() {
			fmt.Printf("Error in worker: %v\n", err)
		}
	}()

	a.workerManager.WaitAll()
	fmt.Println("All workers completed!")
}
