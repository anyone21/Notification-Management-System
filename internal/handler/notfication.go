package handler

import (
	"errors"
	"net/http"

	"github.com/anyone21/notification_server/internal/notification"
	"github.com/anyone21/notification_server/internal/service"
	"github.com/gin-gonic/gin"
)

type NotificationRequest struct {
	Message string `json:"message"`
	Title   string `json:"title"`
}

// NotificationHandler holds the service dependency.
type NotificationHandler struct {
	service *service.NotificationService
}

// UpdateStatusRequest struct
type UpdateNotificationRequest struct {
	Status string `json:"status" binding:"required"`
}

// NewNotificationHandler creates a new NotificationHandler.
func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		service: service,
	}
}

// CreateNotification handles POST /api/v1/notifications
// Create Notifications
func (h *NotificationHandler) CreateNotification(c *gin.Context) {
	var req NotificationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	notification, err := h.service.CreateNotification(
		req.Title,
		req.Message,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create notification",
		})
		return
	}

	c.JSON(http.StatusCreated, notification)
}

// Create GetAllNotification GET /api/v1/notifications
// List Notifications
func (h *NotificationHandler) GetAllNotifications(c *gin.Context) {
	notifications, err := h.service.GetAllNotifications()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve notifications",
		})
		return
	}
	c.JSON(http.StatusOK, notifications)
}

// Get a notification by ID GET /api/v1/notifications/id
// List notification by ID
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	id := c.Param("id")

	n, err := h.service.GetNotification(id)

	if err != nil {
		// Status - 404
		if errors.Is(err, notification.ErrNotificationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "notification not found",
			})
			return
		}
		// Status - 500
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve notification",
		})
		return
	}

	// Status - 200
	c.JSON(http.StatusOK, n)
}

// Delete notification by ID DELETE /api/v1/notifications/:id
// Delete notification by ID
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	id := c.Param("id")

	err := h.service.DeleteNotification(id)

	if err != nil {
		// Status - 404
		if errors.Is(err, notification.ErrNotificationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "notification not found",
			})
			return
		}
		// Status - 500
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete notification",
		})
		return
	}

	// Status - 204
	c.Status(http.StatusNoContent)
}

// Update notification PATCH /api/v1/notification/:id
// Update notification
func (h *NotificationHandler) UpdateNotification(c *gin.Context) {
	id := c.Param("id")

	var req UpdateNotificationRequest

	// Parse and validate the request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})

		return
	}

	// call service
	err := h.service.UpdateNotificationStatus(id, req.Status)

	if err != nil {
		if errors.Is(err, notification.ErrNotificationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "notification not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update notification",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "notifcation status update successfully!!",
	})
}
