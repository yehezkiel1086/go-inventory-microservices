package domain

type NotificationMessage struct {
	Email   string `json:"email"`
	Message string `json:"message"`
}

type ConfirmationMessage struct {
	Email            string `json:"email"`
	ConfirmationLink string `json:"confirmation_link"`
}
