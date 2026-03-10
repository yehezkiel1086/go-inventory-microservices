package domain

type NotificationMessage struct {
	Email   string `json:"email"`
	Message string `json:"message"`
}
