package main

import (
	"log"

	"github.com/anyone21/notification_server/internal/handler"
	"github.com/anyone21/notification_server/internal/repository"
	"github.com/anyone21/notification_server/internal/router"
	"github.com/anyone21/notification_server/internal/service"
)

func main() {
	// 1. Create repository
	repo := repository.NewMemoryRepository()

	// 2. Give repository to service
	notificationService := service.NewNotificationService(repo)

	// 3. Give service to handler
	notificationHandler := handler.NewNotificationHandler(notificationService)

	// 4. Give handler to router
	r := router.SetupRouter(notificationHandler)

	// 5. Start server
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}

/*
$ curl -d '{"Message":"He there is a new message-1","Title":"This is Title-1"}' http://localhost:8080/api/v1/notifications
$ curl -d '{"Message":"He there is a new message-2","Title":"This is Title-2"}' http://localhost:8080/api/v1/notifications

Output
{
	"notification_id":"8dc5ba70-9506-4e9a-a65a-4bd211f0eb43",
	"title":"This is the title",
	"message":"He there is a new message",
	"status":"PENDING",
	"created_at":"2026-11-23T20:31:08.375780378Z"
}
*/
