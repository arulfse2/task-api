# Task API

A RESTful task management API built with Go and PostgreSQL.

## Requirements

- Go 1.27 or later
- PostgreSQL

## Setup

1. Copy the example environment file:

   ```sh
   copy .env.example .env
   ```

2. Update `.env` with your PostgreSQL credentials.

3. Create the `tasks` table:

   ```sql
   CREATE TABLE tasks (
       id SERIAL PRIMARY KEY,
       title VARCHAR(255) NOT NULL,
       description TEXT,
       completed BOOLEAN NOT NULL DEFAULT FALSE,
       created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
   );
   ```

4. Install dependencies and start the API:

   ```sh
   go mod download
   go run ./cmd/api
   ```

The API runs at `http://localhost:8080`.

## API Endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/health` | Health check |
| GET | `/tasks` | List all tasks |
| GET | `/tasks/{id}` | Get a task |
| POST | `/tasks` | Create a task |
| PUT | `/tasks/{id}` | Update a task |
| DELETE | `/tasks/{id}` | Delete a task |

### Create a task

```sh
curl -X POST http://localhost:8080/tasks ^
  -H "Content-Type: application/json" ^
  -d "{\"title\":\"Learn Go\",\"description\":\"Build the Task API\"}"
```
