# Auth Server Project

A complete authentication system with a Go backend and React frontend.

## Project Structure

- `backend/`: Go API server with SQLite and JWT auth
- `frontend/`: React + TypeScript Single Page Application

## Quick Start with Docker

The easiest way to run the entire stack is using Docker Compose.

### Prerequisites

- Docker and Docker Compose installed

### Running the App

1. Start the services:
   ```bash
   docker compose up --build
   ```

2. Access the application:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

3. Stop the services:
   ```bash
   docker compose down
   ```

## Development

### Backend
See [backend/README.md](backend/README.md) for detailed backend documentation.

### Frontend
See [frontend/README.md](frontend/README.md) for detailed frontend documentation.

## CI/CD

GitHub Actions are configured in `.github/workflows` at the root:
- **Backend CI**: Runs Go build and tests on changes to `backend/`.
- **Frontend CI**: Runs Node build on changes to `frontend/`.

### Running CI Locally

You can run the CI pipelines locally using act.

1. Install `act`: `brew install act`
2. Run the backend CI:
   ```bash
   act -j lint --container-architecture linux/amd64
   act -j build --container-architecture linux/amd64
   ```
