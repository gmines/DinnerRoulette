# Docker Setup for Recipeasy

This project is containerized using Docker Compose with three services:
- **MySQL Database** - Stores recipe data
- **Go Backend API** - REST API server
- **React Frontend** - Web application served by Nginx

## Prerequisites

- Docker and Docker Compose installed
- Ports 3000, 8080, and 3306 available (or configure different ports in `.env`)

## Quick Start

1. **Create `.env` file** (copy from `.env.example`):
   ```bash
   cp .env.example .env
   ```

2. **Edit `.env` file** if needed to customize:
   - Database credentials
   - Port mappings
   - Backend URL for frontend

3. **Build and start all services**:
   ```bash
   docker compose up --build
   ```

4. **Access the application**:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - MySQL: localhost:3306

## Environment Variables

The `.env` file contains the following variables:

- `MYSQL_ROOT_PASSWORD` - MySQL root password
- `MYSQL_DATABASE` - Database name
- `MYSQL_USER` - Database user
- `MYSQL_PASSWORD` - Database user password
- `MYSQL_PORT` - MySQL port mapping
- `DATABASE_URL` - Go backend database connection string
- `BACKEND_PORT` - Backend API port
- `FRONTEND_PORT` - Frontend web port
- `REACT_APP_BACKEND_URL` - Backend URL used by React app (should be accessible from browser)
- `CORS_ALLOWED_ORIGINS` - Comma-separated list of allowed CORS origins

## Docker Compose Commands

- **Start services**: `docker compose up`
- **Start in background**: `docker compose up -d`
- **Rebuild and start**: `docker compose up --build`
- **Stop services**: `docker compose down`
- **View logs**: `docker compose logs -f`
- **View specific service logs**: `docker compose logs -f backend`

## Architecture

### Multi-Stage Builds

Both Dockerfiles use multi-stage builds for smaller final images:

- **Go Backend**: Builds in `golang:1.21-alpine`, copies binary to `alpine:latest`
- **React Frontend**: Builds in `node:18-alpine`, copies static files to `nginx:alpine`

### Services

1. **db** (MySQL 8.0)
   - Persistent data volume
   - Health checks for startup coordination
   - Auto-creates database schema on first connection

2. **backend** (Go API)
   - Waits for database to be healthy
   - Connects using `DATABASE_URL` from `.env`
   - Exposes port 8080

3. **frontend** (React + Nginx)
   - Builds React app with backend URL
   - Serves static files via Nginx
   - Exposes port 3000 (mapped to Nginx port 80)

## Troubleshooting

### Database connection issues
- Ensure MySQL container is healthy: `docker compose ps`
- Check database credentials in `.env`
- Verify `DATABASE_URL` format: `user:password@tcp(host:port)/database`

### Frontend can't connect to backend
- Verify `REACT_APP_BACKEND_URL` in `.env` is accessible from your browser
- Check CORS settings in backend
- Ensure backend container is running: `docker compose ps`

### Port conflicts
- Change port mappings in `.env` file
- Stop conflicting services using those ports

### Rebuild after code changes
```bash
docker compose up --build
```

## Development

For development, you may want to mount source code as volumes for hot-reloading. This setup is optimized for production builds. For development, consider using the services directly without Docker or modify the docker-compose.yml to add volume mounts.

