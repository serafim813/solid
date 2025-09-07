package factory

import (
	"math/rand"
	"solid/app"

	"github.com/google/uuid"
)

type MessageFactory struct{}

func NewMessageFactory() *MessageFactory {
	return &MessageFactory{}
}

func (f *MessageFactory) CreateDebtNotification() ([]byte, string, string, error) {
	debt := app.DebtInfo{
		Customer: app.Person{
			Name:    uuid.NewString(),
			Surname: uuid.NewString(),
			About:   "Some info",
		},
		Debt: rand.Int63n(100000),
	}

	message := app.NewMessage(&debt)
	messageBytes, err := message.Marshal()
	if err != nil {
		return nil, "", "", err
	}

	emailFrom := debt.Customer.Surname + "@example.com"
	emailTo := debt.Customer.Name + "@example.com"

	return messageBytes, emailFrom, emailTo, nil
}
