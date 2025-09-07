package main

import (
	"solid/app"
	"solid/app/factory"
	"solid/app/manager"
	"solid/app/sender"
	"solid/app/service"
)

func main() {
	// Создаем зависимости
	emailClient := sender.NewEmailClient("localhost", "1111")
	emailSender := sender.NewEmailSender(emailClient)
	messageFactory := factory.NewMessageFactory()
	notificationService := service.NewNotificationService(emailSender, messageFactory)
	workerManager := manager.NewWorkerManager()

	// Создаем приложение с внедренными зависимостями
	app := app.NewApp(notificationService, workerManager)
	app.Run()
}
