# Task API

A RESTful task management API built with Go and PostgreSQL.

## Requirements

- Go 1.27 or later
- PostgreSQL

## Setup

1. Create a separate environment file for each environment:

   ```sh
   copy .env.example .env.dev
   copy .env.example .env.test
   copy .env.example .env.prod
   ```

2. Set different PostgreSQL credentials in each file. Select the file with `APP_ENV`:

   ```powershell
   $env:APP_ENV = "dev"
   ```

3. Install dependencies and start the API:

   ```sh
   go mod download
   go run ./cmd/api
   ```

Set `$env:APP_ENV = "test"` or `$env:APP_ENV = "prod"` to load `.env.test` or `.env.prod`. The app loads `.env.<APP_ENV>`; if `APP_ENV` is unset, it loads `.env`. Existing process environment variables take precedence over values in the selected file. If the selected file is missing, the app uses process environment variables. Keep real environment files out of source control; `.env.*` files are ignored by Git. In production, prefer injecting secrets through the deployment environment or secret manager.

On startup, the SQL initializer creates the `tasks` table with UUID task IDs if it does not exist. Three example tasks are inserted only when the table is empty. The first startup after upgrading from integer IDs resets the `tasks` table, deleting existing rows before reseeding.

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
