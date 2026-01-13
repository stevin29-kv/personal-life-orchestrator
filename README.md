# Personal Life Orchestrator

A microservices-based personal productivity system built with Go and gRPC. This project helps you manage tasks, calendar events, and priorities to answer the question: **"What should I do today?"**

## 🎯 Phase 1 - Core MVP

**Goal**: Enable a user to define themselves, add tasks, block calendar time, and ask the system **"What should I do today / next?"**

### Phase 1 Services

- **user-service**: Manages user accounts and preferences (working hours, energy profile)
- **task-service**: Handles task creation, tracking, and completion
- **calendar-service**: Manages calendar events and calculates free time slots
- **priority-service**: The "brain" - scores and ranks tasks to answer "what should I do?"
- **gateway-service**: Single entry point that orchestrates the answer

### Not in Phase 1

- ❌ **habit-service**: Deferred to Phase 2
- ❌ **notification-service**: Deferred to Phase 2

## 🏗️ Architecture

This project follows a microservices architecture with clean separation of concerns:

**Phase 1 Flow**:
```
Client → Gateway → Priority Service
                    ├── Task Service (pending tasks)
                    ├── Calendar Service (free slots)
                    └── User Service (preferences)
         → Returns ranked action plan
```

## 📁 Project Structure

```
personal-life-orchestrator/
├── proto/                     # Protobuf definitions (single source of truth)
│   ├── common/                # Shared message types
│   ├── user/
│   ├── task/
│   ├── habit/
│   ├── calendar/
│   ├── priority/
│   ├── notification/
│   └── gateway/
│
├── gen/                       # Generated Go code from protobuf
│   ├── common/
│   ├── user/
│   ├── task/
│   ├── habit/
│   ├── calendar/
│   ├── priority/
│   ├── notification/
│   └── gateway/
│
├── services/                  # Microservices
│   ├── user-service/
│   │   ├── cmd/server/       # Application entry point
│   │   ├── internal/
│   │   │   ├── controller/   # gRPC handlers
│   │   │   ├── service/      # Business logic
│   │   │   ├── repository/   # Database access
│   │   │   ├── domain/       # Core entities
│   │   │   └── events/       # Event publishing
│   │   └── migrations/       # Database migrations
│   └── [other services follow same structure]
│
├── pkg/                       # Shared Go packages
│   ├── grpc/                  # gRPC utilities (client, server, interceptors)
│   ├── logger/                # Logging utilities
│   └── config/                # Configuration management
│
├── scripts/
│   └── gen-proto.sh           # Script to generate Go code from protobuf
│
└── go.work                    # Go workspace configuration
```

## 🚀 Prerequisites

- **Go 1.21+**: [Install Go](https://go.dev/doc/install)
- **Protocol Buffers Compiler (protoc)**: [Install protoc](https://grpc.io/docs/protoc-installation/)
- **protoc-gen-go**: `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`
- **protoc-gen-go-grpc**: `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`

> **Note**: Phase 1 uses in-memory storage. No database setup required for MVP.

## 📦 Setup

1. **Clone the repository**:
   ```bash
   git clone https://github.com/stevin29-kv/personal-life-orchestrator.git
   cd personal-life-orchestrator
   ```

2. **Install protobuf plugins** (if not already installed):
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

3. **Generate protobuf code**:
   ```bash
   bash scripts/gen-proto.sh
   ```

4. **Sync workspace dependencies**:
   ```bash
   go work sync
   ```

## 🔧 Development

### Generating Protobuf Code

Whenever you modify `.proto` files, regenerate the Go code:

```bash
bash scripts/gen-proto.sh
```

This script:
- Generates Go code from all `.proto` files
- Outputs generated code to the `gen/` directory
- Maintains proper module structure

### Running Phase 1 Services

**Important**: For Phase 1, services need to run on different ports. Set environment variables:

```bash
# Terminal 1: User Service
cd services/user-service
GRPC_PORT=50051 go run cmd/server/main.go

# Terminal 2: Task Service
cd services/task-service
GRPC_PORT=50052 go run cmd/server/main.go

# Terminal 3: Calendar Service
cd services/calendar-service
GRPC_PORT=50053 go run cmd/server/main.go

# Terminal 4: Priority Service (connects to above services)
cd services/priority-service
GRPC_PORT=50054 TASK_SERVICE_ADDR=localhost:50052 CALENDAR_SERVICE_ADDR=localhost:50053 USER_SERVICE_ADDR=localhost:50051 go run cmd/server/main.go

# Terminal 5: Gateway Service
cd services/gateway-service
GRPC_PORT=50055 PRIORITY_SERVICE_ADDR=localhost:50054 go run cmd/server/main.go
```

Now you can call the Gateway at `localhost:50055` to get today's action plan!

### Environment Variables

Services can be configured using environment variables:

- `ENV`: Environment (default: `local`)
- `GRPC_PORT`: gRPC server port (default: `50051`)
- `DB_HOST`: Database host (default: `localhost`)
- `DB_PORT`: Database port (default: `5432`)
- `DB_NAME`: Database name (default: service name)
- `DB_USER`: Database user (default: `postgres`)
- `DB_PASS`: Database password (default: `postgres`)

Example:
```bash
GRPC_PORT=50052 ENV=production go run cmd/server/main.go
```

## 🏃 Running All Services

You can run all services in separate terminals, or use a process manager like `tmux` or `docker-compose` (when available).

### Using tmux

```bash
# Create a new tmux session
tmux new-session -d -s plo

# Run each service in a separate window
tmux new-window -t plo:1 -n 'user' 'cd services/user-service && go run cmd/server/main.go'
tmux new-window -t plo:2 -n 'task' 'cd services/task-service && go run cmd/server/main.go'
# ... add more windows for other services

# Attach to the session
tmux attach -t plo
```

## 🧪 Testing

```bash
# Run tests for a specific service
cd services/user-service
go test ./...

# Run all tests
go test ./services/.../...
```

## 📊 Phase 1 Scoring Algorithm

The Priority Service uses a simple, explainable scoring system:

1. **Urgency (40% weight)**: Based on due date proximity
   - Overdue: 1.0
   - Due today: 1.0 - (hours until due / 24)
   - Due in 3 days: 0.5 * (1.0 - (hours-24)/48)
   - No due date: 0.1

2. **Time Fit (30% weight)**: Does task fit in available free slot?
   - Fits: 0.3
   - Doesn't fit: 0.05

3. **Energy Match (20% weight)**: Does task effort match user's energy level?
   - Matches: 0.2
   - Doesn't match: 0

4. **Effort Bonus (10% weight)**: Lighter tasks get slight bonus
   - Formula: (3 - effort_level) / 3 * 0.1

Tasks are ranked by total score (highest first).

## 📝 Code Structure

### Service Architecture

Each service follows a clean architecture pattern:

- **Controller**: Handles gRPC requests and responses
- **Service**: Contains business logic
- **Repository**: Manages data persistence
- **Domain**: Core business entities
- **Events**: Publishes domain events

### Adding a New Service

1. Create service directory: `services/my-service/`
2. Add proto definition: `proto/my-service/my-service.proto`
3. Generate code: `bash scripts/gen-proto.sh`
4. Create service structure following the pattern above
5. Add service to `go.work`
6. Update service `go.mod` with dependencies

## 🔌 Phase 1 gRPC Services

### User Service
- `CreateUser`: Create a new user account (email, timezone)
- `GetUser`: Retrieve user information
- `GetPreferences`: Get user preferences (working hours, preferred energy level)

### Task Service
- `CreateTask`: Create a new task (title, due date, effort level)
- `ListPendingTasks`: List all pending tasks for a user
- `CompleteTask`: Mark a task as completed

### Calendar Service
- `CreateEvent`: Create a calendar event (meeting, personal, blocked time)
- `GetFreeSlots`: Get available time slots within a time window

### Priority Service (The Brain)
- `GetTodayPlan`: Returns ranked action plan for today
  - Fetches pending tasks, free slots, and user preferences
  - Scores tasks based on: urgency (40%), time fit (30%), energy match (20%), effort (10%)
  - Returns ordered list of actions
- `GetNextAction`: Returns single best action given available time and energy

### Gateway Service
- `GetTodayDashboard`: Single API that returns today's ranked action plan
  - Orchestrates Priority Service
  - Returns clean, aggregated response to client

## 🛠️ Technology Stack

- **Language**: Go 1.21+
- **RPC Framework**: gRPC
- **Protocol Buffers**: For service definitions
- **Logging**: zap (Uber's structured logger)
- **Workspace Management**: Go Workspaces

## 📚 Dependencies

- `google.golang.org/grpc`: gRPC framework
- `google.golang.org/protobuf`: Protocol Buffers
- `go.uber.org/zap`: Structured logging

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

[Add your license here]

## 👤 Author

**Stevin**

- GitHub: [@stevin29-kv](https://github.com/stevin29-kv)

## 🙏 Acknowledgments

- Built with Go and gRPC
- Inspired by clean architecture principles
