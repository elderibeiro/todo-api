# Go Backend API - Todo List

A production-ready Go backend API using Clean Architecture, structured logging, centralized errors, and file persistence with locking.

## Features

- **Clean Architecture**: Separation of concerns (Domain, Use Case, Infra, Transport).
- **Domain Driven Design**: Domain entities encapsulate business rules.
- **Dependency Injection**: Dependencies injected via `container.go`.
- **JSON Persistence**: Flat file storage with thread/process safety.
- **Structured Logging**: JSON logging via `slog`.
- **Centralized Errors**: Typed errors mapped to HTTP status codes.

## Requirements

- Go 1.21+
- Make (optional)

## Quick Start

1. **Run the API**:
   ```bash
   make run
   # or
   go run ./cmd/api
   ```

2. **Test Endpoints** (in another terminal):

   **Create Todo**:
   ```bash
   curl -X POST -d '{"title": "Buy milk"}' http://localhost:8080/todos
   ```

   **List Todos**:
   ```bash
   curl http://localhost:8080/todos
   ```

   **Get Todo**:
   ```bash
   curl http://localhost:8080/todos/<id>
   ```

   **Update Todo** (Mark as done):
   ```bash
   curl -X PUT -d '{"mark_done": true}' http://localhost:8080/todos/<id>
   ```

   **Delete Todo**:
   ```bash
   curl -X DELETE http://localhost:8080/todos/<id>
   ```

## Project Structure
Same as prompt template.
