package notifications

type Notification struct {
	Title     string
	Message   string
	IconBytes []byte
}

func NewNotification(title, message string, iconBytes []byte) *Notification {
	return &Notification{
		Title:     title,
		Message:   message,
		IconBytes: iconBytes,
	}
}
