# Pitron

Simple task management API with JWT authentication.

## How to Run

### Locally

```
go run main.go
```

### Docker

```
docker build -t pitron .
docker run -p 8080:8080 --env-file .env pitron
```

The server listens on the port configured by the `PORT` environment variable (default: `8080`).

API documentation is available at `/docs` when the server is running.

## Environment Variables

| Variable   | Required | Default                     | Description          |
|------------|----------|-----------------------------|----------------------|
| `PORT`     | No       | `8080`                      | Server listen port   |
| `JWT_SECRET` | Yes   | -                           | Secret for signing JWTs. |
| `SQLITE_DB_FILE_PATH` | No | `pitron.db`            | Path to the SQLite database file. |

All variables can be set via a `.env` file or directly in the environment.

## API

### Authentication

All task endpoints require a `Bearer` token in the `Authorization` header.

#### `POST /api/register`

Create a new account. Returns a JWT token and user info.

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response `201`:
```json
{
  "token": "eyJhbGci...",
  "user": { "id": "...", "email": "user@example.com", "created_at": "...", "updated_at": "..." }
}
```

#### `POST /api/login`

Authenticate with email and password.

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response `200`:
```json
{
  "token": "eyJhbGci...",
  "user": { "id": "...", "email": "user@example.com", "created_at": "...", "updated_at": "..." }
}
```

### Tasks

#### `POST /api/tasks`

Create a new task.

```json
{
  "title": "Buy groceries",
  "description": "Milk, eggs, bread"
}
```

Response `201`:
```json
{
  "id": "...",
  "title": "Buy groceries",
  "description": "Milk, eggs, bread",
  "status": "pending",
  "user_id": "...",
  "created_at": "..."
}
```

#### `GET /api/tasks`

List all tasks for the authenticated user.

Response `200`:
```json
[
  {
    "id": "...",
    "title": "Buy groceries",
    "description": "Milk, eggs, bread",
    "status": "pending",
    "user_id": "...",
    "created_at": "..."
  }
]
```

#### `PUT /api/tasks/:id`

Update a task. All fields are optional. Only the owner can update.

```json
{
  "title": "Buy more groceries",
  "description": "And butter",
  "status": "done"
}
```

Valid status values: `pending`, `done`.

Response `200`: updated task object.

#### `DELETE /api/tasks/:id`

Delete a task. Only the owner can delete.

Response `204`: no content.
