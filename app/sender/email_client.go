package sender

type EmailClient struct {
	ip   string
	port string
}

func NewEmailClient(ip, port string) *EmailClient {
	return &EmailClient{
		ip:   ip,
		port: port,
	}
}

func (c *EmailClient) GetAddress() string {
	return c.ip + ":" + c.port
}
