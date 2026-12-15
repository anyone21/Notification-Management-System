package repository

import (
	"sync"

	"github.com/anyone21/notification_server/internal/notification"
)

type MemoryRepository struct {
	mu            sync.RWMutex
	notifications map[string]notification.Notification // [id] = string(JSON)
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		notifications: make(map[string]notification.Notification),
	}
}

// Store this notification
func (r *MemoryRepository) Save(n notification.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.notifications[n.ID] = n

	return nil
}

// Get all the notifcation
func (r *MemoryRepository) GetAll() ([]notification.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Intilaizing a slize with length = 0 and capacity = len of map
	notifcationCollection := make([]notification.Notification, 0, len(r.notifications))
	for _, n := range r.notifications {
		notifcationCollection = append(notifcationCollection, n)
	}

	return notifcationCollection, nil
}

// Get notification from id
func (r *MemoryRepository) GetById(id string) (notification.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, exists := r.notifications[id]

	if !exists {
		return notification.Notification{}, notification.ErrNotificationNotFound
	}
	return data, nil
}

// Delete notification by id
func (r *MemoryRepository) DeleteById(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.notifications[id]

	if !exists {
		return notification.ErrNotificationNotFound
	}

	delete(r.notifications, id)

	return nil

}

// Update status
func (r *MemoryRepository) UpdateStatus(id string, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	n, exists := r.notifications[id]

	if !exists {
		return notification.ErrNotificationNotFound
	}

	n.Status = status
	r.notifications[id] = n

	return nil
}
