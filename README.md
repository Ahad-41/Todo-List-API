# 📝 Todo List API

A robust, secure, and high-performance Todo List API built with **Go** using **Domain-Driven Design (DDD)** and **Hexagonal Architecture**.

This project is based on the [Todo List API](https://roadmap.sh/projects/todo-list-api) challenge from roadmap.sh.

---

## 🚀 Features

- **JWT Authentication**: Secure user login and registration with token-based authentication.
- **Todo CRUD**: Full Create, Read, Update, and Delete operations for todo items.
- **Ownership Validation**: Users can only access and modify their own todos.
- **Pagination**: Supports paginated results for the todo list.
- **Redis Caching**: High-performance caching for todo lists to reduce database load.
- **Rate Limiting**: IP-based rate limiting using Redis to prevent API abuse.
- **Clean Architecture**: Decoupled layers for easy maintenance and testing.

---

## 🛠️ Tech Stack

- **Language**: Go (Golang)
- **Database**: PostgreSQL
- **Caching & Rate Limiting**: Redis
- **Security**: JWT (JSON Web Tokens), bcrypt for password hashing
- **Containerization**: Docker (for Redis)
- **Architecture**: DDD / Hexagonal Architecture

---

## 📂 Project Structure

```text
todo-list-api/
├── cmd/               # Application Entrypoint & Dependency Injection
├── config/            # Configuration management
├── domain/            # Core business models
├── infra/             # Infrastructure (DB, Redis connection)
├── migrations/        # SQL migration files
├── repo/              # Repository implementations (DB Adapters)
├── rest/              # Presentation layer (HTTP Handlers & Middlewares)
├── todo/              # Todo domain logic & service
├── user/              # User domain logic & service
├── util/              # Helpers (JWT, Password hashing, Context)
└── main.go            # App entry point
```

---

## 🚦 Getting Started

### Prerequisites

- Go (1.22+)
- Docker (for Redis)
- PostgreSQL database

### Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd todo-list-api
   ```

2. Set up environment variables:
   Create a `.env` file and configure your DB and Redis credentials.

3. Start Redis using Docker:
   ```bash
   sh ./redis_up.sh
   ```

4. Run the application:
   ```bash
   go run main.go
   ```

---

## 🛣️ API Endpoints

### Authentication
- `POST /register`: Register a new user
- `POST /login`: Login and receive a JWT

### Todos (Requires Auth)
- `GET /todos`: List all todos (paginated)
- `GET /todos/{id}`: Get a single todo by ID
- `POST /todos`: Create a new todo
- `PUT /todos/{id}`: Update an existing todo
- `DELETE /todos/{id}`: Delete a todo

---

## 📐 Architecture Highlights

This project follows **Hexagonal Architecture**, which separates the core business logic from external concerns (like the DB or HTTP framework). 

- **Ports**: Interfaces defined in `todo/port.go` and `rest/handlers/todo/port.go`.
- **Adapters**: The HTTP handlers and SQL repositories implement these interfaces.
- **ID Handling**: `UserID` is securely extracted from the JWT token and passed via `context` using type-safe helpers.

---
