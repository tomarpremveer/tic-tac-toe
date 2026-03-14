# Tic-Tac-Toe Project

A full-stack, dockerized Tic-Tac-Toe application backbone.

## Tech Stack
- **Backend:** Go 1.23
- **Frontend:** React (Vite)
- **Database:** PostgreSQL 15
- **Orchestration:** Docker Compose

## Getting Started

### Prerequisites
- Docker and Docker Compose installed on your system.

### Running the Application

To start all services:

```bash
docker-compose up --build
```

### Services
- **Frontend:** [http://localhost:5173](http://localhost:5173)
- **Backend API:** [http://localhost:8080/api/health](http://localhost:8080/api/health)
- **Database:** `localhost:5432`

## Project Structure
- `/backend`: Go source code and Dockerfile.
- `/frontend`: React source code and Dockerfile.
- `docker-compose.yml`: Service orchestration.

## Debugging (Delve)

To run the application in debug mode:

1. Start the services with the debug configuration:
   ```bash
   docker-compose -f docker-compose.debug.yml up --build
   ```
2. In VS Code, go to the "Run and Debug" view and select **"Connect to Docker (Delve)"**.
3. Set your breakpoints and start debugging.

The debug build disables Go compiler optimizations (`-N -l`) to ensure accurate breakpoint behavior.
