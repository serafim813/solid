package sender

import "fmt"

// EmailSender реализует MessageSender
type EmailSender struct {
	client *EmailClient
}

func NewEmailSender(client *EmailClient) *EmailSender {
	return &EmailSender{
		client: client,
	}
}

func (s *EmailSender) Send(emailFrom, emailTo string, message []byte) error {
	// Здесь была бы реальная логика отправки через emailClient
	fmt.Printf("Sending email via %s\n", s.client.GetAddress())
	fmt.Printf("From: %s\nTo: %s\nMessage: %s\n", emailFrom, emailTo, string(message))
	fmt.Println("Email sent successfully!")
	return nil
}
