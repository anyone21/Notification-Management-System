package router

import (
	"github.com/anyone21/notification_server/internal/handler"
	"github.com/gin-gonic/gin"
)

func SetupRouter(notificationHandler *handler.NotificationHandler) *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		v1.POST("/notifications", notificationHandler.CreateNotification)
		v1.GET("/notifications", notificationHandler.GetAllNotifications)
		v1.GET("/notifications/:id", notificationHandler.GetNotification)
		v1.DELETE("/notifications/:id", notificationHandler.DeleteNotification)
		v1.PATCH("/notifications/:id", notificationHandler.UpdateNotification)
	}
	return r
}
