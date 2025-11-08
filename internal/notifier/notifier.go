package notifier

import (
	"an2linuxserver/internal/notifications"
)

type Notifier interface {
	Send(notification *notifications.Notification) error
}
