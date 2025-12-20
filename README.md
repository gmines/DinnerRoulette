# Recipeasy

**Recipeasy** is a full-stack web application that helps users discover recipes based on ingredients they have available. The application allows users to add ingredients they have on hand, search for recipes using those ingredients, and manage weekly meal planning. It integrates with the Spoonacular API to provide recipe recommendations.

## Features

- **Ingredient Management**: Add and track ingredients you have available
- **Recipe Discovery**: Search for recipes based on today's ingredients using the Spoonacular API
- **Weekly Menu Planning**: Save and manage weekly meal plans
- **Modern Web Interface**: Clean, responsive React-based user interface
- **RESTful API**: Go-based backend with well-structured endpoints
- **Docker Support**: Fully containerized with Docker Compose for easy deployment

## Architecture Overview

Recipeasy follows a three-tier architecture:

```
┌─────────────────┐
│  React Frontend │  (User Interface)
│   (Port 3000)   │
└────────┬────────┘
         │ HTTP/REST
         ▼
┌─────────────────┐
│   Go Backend    │  (API Server)
│   (Port 8080)   │
└────────┬────────┘
         │
    ┌────┴────┐
    │        │
    ▼        ▼
┌────────┐ ┌──────────────┐
│ MySQL  │ │ Spoonacular  │
│  DB    │ │     API      │
└────────┘ └──────────────┘
```

## Components

### 1. Frontend (React + TypeScript)

**Location**: `RecipeFrontendReact/`

The frontend is a React application built with TypeScript that provides the user interface for the application.

**Key Features**:
- **Ingredient Management UI**: Form to add new ingredients and display today's ingredients
- **Recipe Search Interface**: Button to trigger recipe searches based on available ingredients
- **Recipe Display**: Grid layout showing recipe cards with titles and links to full recipes
- **Real-time Updates**: Automatic refresh of ingredient lists after adding new items
- **Error Handling**: User-friendly error messages and loading states

**Technology Stack**:
- React 19.1.0
- TypeScript
- React Scripts for building
- CSS for styling

**Key Files**:
- `src/App.tsx` - Main application component
- `src/api.ts` - API client for backend communication
- `src/App.css` - Application styles

**API Integration**:
- Communicates with Go backend via REST API
- Uses environment variable `REACT_APP_BACKEND_URL` for backend URL configuration
- Handles CORS for cross-origin requests

### 2. Backend API (Go)

**Location**: `recipe-server/`

The backend is a Go-based REST API server that handles business logic, database operations, and external API integration.

**Key Features**:
- **RESTful Endpoints**: Three main endpoints for ingredients, weekly menus, and recipe search
- **Database Management**: Automatic schema initialization and connection pooling
- **External API Integration**: Integrates with Spoonacular API for recipe discovery
- **CORS Support**: Configurable CORS middleware for frontend communication
- **Error Handling**: Comprehensive error handling and logging

**API Endpoints**:

1. **`GET /ingredients`** - Retrieve all ingredients added today
2. **`POST /ingredients`** - Add a new ingredient
3. **`GET /weekly-menu`** - Retrieve all saved weekly menus
4. **`POST /weekly-menu`** - Save a new weekly menu
5. **`GET /search-recipes`** - Search for recipes based on today's ingredients

**Technology Stack**:
- Go 1.21
- MySQL driver (`github.com/go-sql-driver/mysql`)
- CORS middleware (`github.com/rs/cors`)
- Standard library HTTP server

**Project Structure**:
```
recipe-server/
├── main.go           # Application entry point and server setup
├── database/         # Database connection and schema management
│   └── database.go
├── models/           # Data models (Ingredient, WeeklyMenu)
│   └── models.go
├── routes/           # HTTP route handlers
│   ├── routes.go
│   └── routes_test.go
└── services/         # Business logic and external API integration
    ├── recipes.go
    └── recipes_test.go
```

**Key Components**:

- **Database Layer** (`database/database.go`):
  - Manages MySQL connection using connection string from environment
  - Auto-creates database tables (Ingredients, WeeklyMenus) on first connection
  - Provides connection pooling and error handling

- **Route Handlers** (`routes/routes.go`):
  - `HandleIngredients`: Manages ingredient CRUD operations
  - `HandleWeeklyMenu`: Manages weekly menu storage and retrieval
  - `HandleSearchRecipes`: Fetches today's ingredients and triggers recipe search

- **Recipe Service** (`services/recipes.go`):
  - Integrates with Spoonacular API
  - Searches recipes by ingredients
  - Transforms API responses to application format
  - Requires `SPOONACULAR_API_KEY` environment variable

### 3. Database (MySQL)

**Location**: Managed via Docker Compose

MySQL 8.0 database that stores application data persistently.

**Schema**:

1. **Ingredients Table**:
   - `ID` (INT, Primary Key, Auto Increment)
   - `Name` (VARCHAR(255)) - Ingredient name
   - `AddedDate` (DATETIME) - Timestamp when ingredient was added

2. **WeeklyMenus Table**:
   - `ID` (INT, Primary Key, Auto Increment)
   - `Recipes` (TEXT) - JSON array of recipe names
   - `WeekDate` (VARCHAR(50)) - Week identifier/date

**Features**:
- Automatic schema initialization on first connection
- Persistent data storage via Docker volumes
- Health checks for container orchestration

### 4. External Services

**Spoonacular API**:
- Third-party recipe API for recipe discovery
- Requires API key (set via `SPOONACULAR_API_KEY` environment variable)
- Used by the backend to search recipes based on ingredients
- Returns recipe titles, IDs, and generates recipe URLs

## Technology Stack

### Frontend
- **React** 19.1.0 - UI framework
- **TypeScript** - Type safety
- **React Scripts** - Build tooling
- **Nginx** - Web server (production)

### Backend
- **Go** 1.21 - Programming language
- **MySQL** 8.0 - Database
- **Spoonacular API** - Recipe data source

### Infrastructure
- **Docker** - Containerization
- **Docker Compose** - Orchestration
- **Alpine Linux** - Minimal base images

## Quick Start

### Prerequisites

- Docker and Docker Compose installed
- Spoonacular API key (get one at [spoonacular.com](https://spoonacular.com/food-api))

### Running with Docker (Recommended)

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd Recipeasy
   ```

2. **Create environment file**:
   ```bash
   cp .env.example .env
   ```

3. **Edit `.env` file** and add your Spoonacular API key:
   ```env
   SPOONACULAR_API_KEY=your_api_key_here
   ```

4. **Start all services**:
   ```bash
   docker compose up --build
   ```

5. **Access the application**:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

For detailed Docker setup instructions, see [README-DOCKER.md](./README-DOCKER.md).

### Running Locally (Development)

#### Backend

1. **Navigate to backend directory**:
   ```bash
   cd recipe-server
   ```

2. **Set environment variables**:
   ```bash
   export DATABASE_URL="user:password@tcp(localhost:3306)/recipe_server"
   export SPOONACULAR_API_KEY="your_api_key"
   ```

3. **Install dependencies and run**:
   ```bash
   go mod download
   go run main.go
   ```

#### Frontend

1. **Navigate to frontend directory**:
   ```bash
   cd RecipeFrontendReact
   ```

2. **Install dependencies**:
   ```bash
   npm install
   ```

3. **Set environment variable** (optional, defaults to `http://localhost:8080`):
   ```bash
   export REACT_APP_BACKEND_URL=http://localhost:8080
   ```

4. **Start development server**:
   ```bash
   npm start
   ```

## Environment Variables

### Backend
- `DATABASE_URL` - MySQL connection string (format: `user:password@tcp(host:port)/database`)
- `SPOONACULAR_API_KEY` - API key for Spoonacular recipe service
- `CORS_ALLOWED_ORIGINS` - Comma-separated list of allowed CORS origins

### Frontend
- `REACT_APP_BACKEND_URL` - Backend API URL (default: `http://localhost:8080`)

### Docker
See `.env.example` for all Docker-related environment variables.

## Project Structure

```
Recipeasy/
├── recipe-server/              # Go backend API
│   ├── main.go
│   ├── database/
│   ├── models/
│   ├── routes/
│   ├── services/
│   ├── Dockerfile
│   └── go.mod
├── RecipeFrontendReact/        # React frontend
│   ├── src/
│   │   ├── App.tsx
│   │   ├── api.ts
│   │   └── App.css
│   ├── public/
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
├── docker-compose.yml          # Docker orchestration
├── .env.example                # Environment variables template
└── README.md                   # This file
```

## Development

### Running Tests

**Backend Tests**:
```bash
cd recipe-server
go test ./...
```

**Frontend Tests**:
```bash
cd RecipeFrontendReact
npm test
```

### Building for Production

**Backend**:
```bash
cd recipe-server
go build -o recipe-server main.go
```

**Frontend**:
```bash
cd RecipeFrontendReact
npm run build
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

See [LICENSE](./LICENSE) file for details.

## Additional Documentation

- [Docker Setup Guide](./README-DOCKER.md) - Detailed Docker and Docker Compose instructions
