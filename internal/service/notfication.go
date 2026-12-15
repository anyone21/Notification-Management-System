package service

import (
	"time"
	"uuid"

	"github.com/anyone21/notification_server/internal/notification"
)

type NotificationRepository interface {
	Save(n notification.Notification) error
	GetAll() ([]notification.Notification, error)
	GetById(id string) (notification.Notification, error)
	DeleteById(id string) error
	UpdateStatus(id string, status string) error
}

type NotificationService struct {
	respository NotificationRepository
}

// constructor
func NewNotificationService(respository NotificationRepository) *NotificationService {
	return &NotificationService{
		respository: respository,
	}
}

func (s *NotificationService) CreateNotification(title string, message string) (notification.Notification, error) {
	n := notification.Notification{
		ID:        uuid.New().String(),
		Title:     title,
		Message:   message,
		Status:    "PENDING",
		CreatedAt: time.Now(),
	}

	if err := s.respository.Save(n); err != nil {
		return notification.Notification{}, err
	}
	return n, nil
}

func (s *NotificationService) GetAllNotifications() ([]notification.Notification, error) {
	notifications, err := s.respository.GetAll() // here The service delegates retrieval to the repository.
	if err != nil {
		return nil, err
	}
	return notifications, nil

	// Note: Important architectural principle: Each layer should handle errors it understands and propagate errors it cannot meaningfully resolve
}

func (s *NotificationService) GetNotification(id string) (notification.Notification, error) {
	n, err := s.respository.GetById(id)
	if err != nil {
		return notification.Notification{}, err
	}
	return n, nil
	// Note: Notice that the service doesn't handle HTTP status codes
}

func (s *NotificationService) DeleteNotification(id string) error {
	return s.respository.DeleteById(id)
}

func (s *NotificationService) UpdateNotificationStatus(id string, status string) error {
	return s.respository.UpdateStatus(id, status)
}
