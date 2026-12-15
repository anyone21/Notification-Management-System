package notification

import (
	"errors"
	"time"
)

type Notification struct {
	ID        string    `json:"notification_id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

var ErrNotificationNotFound = errors.New("notification not found")
