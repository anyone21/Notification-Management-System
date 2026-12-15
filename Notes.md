## MileStone - 1
```
curl
  │
  │ POST /api/v1/notifications
  ▼
┌──────────────┐
│ Gin Router   │
└──────┬───────┘
       ▼
┌──────────────┐
│   Handler    │
│ parse JSON   │
└──────┬───────┘
       ▼
┌──────────────┐
│   Service    │
│              │
│ generate ID  │
│ set status   │
│ set timestamp│
└──────┬───────┘
       ▼
┌──────────────┐
│ Notification │
└──────────────┘
       │
       ▼
    Response
```
```JSON
Example Request: 
$ curl -d '{"Message":"He there is a new message","Title":"This is the title"}' http://localhost:8080/api/v1/notifications

Output:
{
	"notification_id":"8dc5ba70-9506-4e9a-a65a-4bd211f0eb43",
	"title":"This is the title",
	"message":"He there is a new message",
	"status":"PENDING",
	"created_at":"2026-11-23T20:31:08.375780378Z"
}
```

## MileStone - 2
Introduction of Repository: Provide the application with a way to store and retrieve notifcations without the application caring how storage works.
```
                    HTTP
                     │
                     ▼
                ┌─────────┐
                │ Handler │
                └────┬────┘
                     │
                     ▼
                ┌─────────┐
                │ Service │
                └────┬────┘
                     │
                     │ Save(notification)
                     ▼
              ┌──────────────┐
              │  Repository  │
              └──────┬───────┘
                     │
                     ▼
              ┌──────────────┐
              │   Storage    │
              └──────────────┘
```
For first implementation we will use memory that is:
Repository --> Go map

For later version we will use Postgres
Repository ---> Postgres

Design Pattern:

NotificationService
        │
        ▼
NotificationRepository
        │
        ▼
MemoryRepository

Because The service knows what it wants:
"Save this notification."

The repository knows how to do it.

That's an important separation.

So in this the dependency chain looks like:
```
                    main.go
                       │
             creates everything
                       │
          ┌────────────┴────────────┐
          ▼                         ▼
 MemoryRepository          NotificationService
          │                         │
          │ implements              │ uses
          └──────────────►  Interface
                                    │
                                    ▼
                                Handler
                                    │
                                    ▼
                                  Gin
```

Functionally main.go must do

```
Create MemoryRepository
          ↓
Create NotificationService(repository)
          ↓
Create NotificationHandler(service)
          ↓
Create Router(handler)
          ↓
Start server
```


## MileStone - 3
Here we are going to implement the GetAll() notifcation functionality.

One thing we have to take care while reading from notifcations map.

suppose we do below:
```go
for id, note:= range r.notifcations {

}
```

while the server may simultaneously be doing:
```go
r.notifications[n.ID] = n
```

Because our server is concurrent due to which read and write may happen concurrently.

So, our GetAll() should aquire a read lock as we have implemented write lock in Save()

Read Operation:
```go
Read operation
     ↓
RLock()
     ↓
read map
     ↓
RUnlock()
```

Write Operation:
``golang
Write operation
     ↓
Lock()
     ↓
modify map
     ↓
Unlock()
```

This is why in memory.go we have choosen sync.RWMutex.

In the previous Milestone we have implemented:
```go
POST /api/v1/notifications
        ↓
       Save
```

In this milestone we will:
```
GET /api/v1/notifications
        ↓
      GetAll
        ↓
   return JSON
```

Before going forward we should clear ourselves where should we put GetAll() there are few question we have to clear:-

Question - 1: Why should GetAll() be part of NotificationRepository instead of having the service directly access the MemoryRepository?

Answer: You said:
memory is not fixed today we are using map tomorrow we can use postgres

Exactly.

The repository interface should describe what the service needs, not the storage technology.

So:

```go
Service
   │
   │ "Give me all notifications"
   ▼
NotificationRepository
   │
   ├── MemoryRepository → Go map
   │
   └── PostgresRepository → PostgreSQL
```
The service doesn't need to change when the storage implementation changes.


Question - 2: What do you think the signature of GetAll() should be?

Answer: Assuming your package name is notification, that's the right idea.

Conceptualy:
    GetAll() ([]notification.Notification, error)

Why the error?

Because repository operations can fail.

For memory:
    map → probably doesn't fail

But later:
    PostgreSQL → query could fail

The interface prepares us for that without making the service depend on PostgreSQL.

Question - 3: Why should GetAll() return a slice of Notification rather than expose the underlying:
    map[string]Notification

What I was trying to get you to see is why the repository shouldn't return the map itself.

Imagine the repository returned:
map[string]Notification

Then the service would know:
"Oh, my repository stores things using a map."

But that's an implementation detail.

The service only needs:
"Give me the notifications."

It doesn't need to know:
"Give me the internal map you're using to store them."

So:
GOOD

Service
   ↓
[]Notification

rather than:
BAD

Service
   ↓
map[string]Notification

The second leaks the storage implementation outside the repository.

Question - 4: Why do you think we should use RLock() instead of Lock() when implementing GetAll()?

Answer: 
RLock() allows multiple readers simultaneously.
Lock() allows only one writer and excludes readers.
RUnlock() releases the read lock.

Now we have to Expose this GetAll() functionality through service layer


Reposisbilty of Each layer:
We have three different responsibilities:

* Repositor -- Store and retrieve notifications
* Service -- Coordinate application/business operations
* Handler -- Handle HTTP requests and responses

The service shouldn't care whether notifications are stored in a Go map, PostgreSQL, or something else.



The flow should be:
```            
            Handler
    Receives HTTP GET request
                |
                |
                V
            Service
    Calls repository.GetAll()
                |
                |
                V
            Repository
    Retrieves notifications from storage
                |
                |
                V
        []Notification
    Returns the collection to the service
```

Why not access MemoryRepository directly?
Suppose tomorrow you replace:
MemoryRepository


with:
PostgresRepository


If your service depends on the concrete MemoryRepository, you may need to change the service.

But your service already depends on this interface:
type NotificationRepository interface {
    Save(n notification.Notification) error
    GetAll() ([]notification.Notification, error)
}


Therefore, it can simply call:
s.repository.GetAll()

It doesn't need to know which implementation is behind that interface.

That's the benefit of programming against an abstraction.

We don't want that.
Our service now exposes:
GetAllNotifications() ([]notification.Notification, error)

The handler needs to:
1. Receive the HTTP GET request.
2. Call the service.
3. Check whether an error occurred.
4. Return the notifications as JSON.
Our endpoint will be:
GET /api/v1/notifications


Below is the complete flow:
```
HTTP GET
   ↓
Gin Router
   ↓
Handler
   ↓
Service
   ↓
NotificationRepository
   ↓
MemoryRepository
   ↓
map
   ↓
[]Notification
   ↑
   │
Service
   ↑
   │
Handler
   ↓
HTTP 200 + JSON
```

Summary of this milestone:

Dependency direction:
```
Handler
   ↓
Service
   ↓
Interface
   ↓
Implementation
```

Task: GetAll() ([]notification.Notification, error)

returns every notification.

Imagine we eventually have:
10 notifications
100,000 notifications
10 million notifications

Would it still make sense for:
GET /api/v1/notifications

to retrieve everything at once?

Probably not.

But don't implement **pagination** yet.


## MileStone - 4
In this milstone we will develope one more API to Get one notification

## Phases

1. Phase 1 — Core notification API In progress
   Build the foundation.
   * POST /notifications — Create notification
   * GET /notifications — List notifications
   * GET /notifications/{id} — Get one notification
   * DELETE /notifications/{id} — Delete notification
   * PATCH /notifications/{id} — Update notification status. For this version we are only updating the STATUS
   - Input validation and proper error handling
2. Phase 2 — Persistent storage
   
   Replace the in-memory map with PostgreSQL.
   - Database schema
   - Database connection management
   - Repository implementation
   - Migrations
   - Transactions and indexes
3. Phase 3 — Actual notification delivery
   
   Make notifications do something beyond being stored.
   - Understand mobile push notification architecture
   - APNs integration for iOS
   - Device tokens
   - Delivery status
   - Handle delivery failures
4. Phase 4 — Asynchronous processing
   
   Introduce queues and workers.
   - Why synchronous delivery becomes problematic
   - Producer-consumer architecture
   - Background workers
   - Redis or a message broker
   - Retry mechanisms
5. Phase 5 — Reliability
   
   Make the system resilient.
   - Retry policies and exponential backoff
   - Dead-letter queues
   - Idempotency
   - Duplicate notification prevention
   - Graceful shutdown
6. Phase 6 — Observability
   
   Understand what is happening inside the system.
   - Structured logging
   - Metrics
   - Prometheus
   - Grafana
   - Distributed tracing
7. Phase 7 — Deployment and infrastructure
   
   Take the application to the cloud.
   - Docker
   - Docker Compose
   - Configuration and secrets
   - CI/CD
   - Cloud deployment
   - Scaling and load balancing