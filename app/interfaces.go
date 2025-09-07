package app

type (
	// MessageSender интерфейс для отправки сообщений
	MessageSender interface {
		Send(emailFrom, emailTo string, message []byte) error
	}

	// MessageFactory интерфейс для создания сообщений
	MessageFactory interface {
		CreateDebtNotification() ([]byte, string, string, error)
	}

	// NotificationService интерфейс для сервиса уведомлений
	NotificationService interface {
		SendNotification() error
	}

	// WorkerManager интерфейс для управления горутинами
	WorkerManager interface {
		StartWorkers(count int, workerFunc func() error)
		WaitAll()
		Errors() <-chan error
	}
)
