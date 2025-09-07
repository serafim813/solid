package service

import (
	"solid/app"
)

type NotificationService struct {
	sender  app.MessageSender
	factory app.MessageFactory
}

func NewNotificationService(sender app.MessageSender, factory app.MessageFactory) *NotificationService {
	return &NotificationService{
		sender:  sender,
		factory: factory,
	}
}

func (s *NotificationService) SendNotification() error {
	message, emailFrom, emailTo, err := s.factory.CreateDebtNotification()
	if err != nil {
		return err
	}

	return s.sender.Send(emailFrom, emailTo, message)
}
