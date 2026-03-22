# CourseVault

A personal course viewer app that streams videos from Google Drive, organized like a Udemy-style course platform.

## What It Does

- **Google Sign-In** — users authenticate with one or more Google accounts (multi-account supported)
- **Drive → Courses** — top-level Google Drive folders = courses, subfolders = sections, video files = lessons
- **Video Streaming** — videos play directly via Google Drive's embed player (no downloading/re-hosting)
- **Per-User Data** — progress, notes, and bookmarks are saved server-side in PostgreSQL
- **Drive Caching** — folder structure is cached in Redis (1h TTL) to avoid hammering the Drive API

## Project Structure

```
coursevault/
├── fe/                     # Frontend — Vanilla HTML/CSS/JS
│   ├── index.html          # Single-page app shell
│   ├── styles.css          # All styles (dark theme, responsive)
│   └── app.js              # Application logic, API calls, state
│
├── be/                     # Backend — Go 1.22 + Gin
│   ├── cmd/server/main.go  # Entrypoint
│   ├── internal/           # Clean architecture layers
│   │   ├── config/         # Environment-based configuration
│   │   ├── domain/         # Domain models (User, Course, etc.)
│   │   ├── handler/        # HTTP handlers (REST JSON API)
│   │   ├── middleware/     # JWT auth, CORS, logging
│   │   ├── repository/    # PostgreSQL queries (sqlx)
│   │   ├── service/       # Business logic (auth, drive, cache)
│   │   └── router/        # Route registration
│   ├── migrations/         # SQL migration files
│   ├── Dockerfile          # Multi-stage Go build
│   ├── go.mod
│   └── go.sum
│
├── docker-compose.yml      # api + postgres + redis + nginx (fe)
├── .env.example            # Required environment variables
└── README.md
```

## Tech Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| **Frontend** | Vanilla HTML/CSS/JS | UI — no framework, no build step |
| **Backend** | Go 1.22 + Gin | REST API server |
| **Database** | PostgreSQL 16 | Users, accounts, progress, notes, bookmarks |
| **Cache** | Redis 7 | Drive folder structure cache (TTL 1h) |
| **Auth** | JWT (HS256, 7d) | App authentication; Google token verified server-side |
| **Video** | Google Drive embed | `https://drive.google.com/file/d/{id}/preview` |
| **Infra** | Docker Compose | All services run locally, zero external infra |

## Getting Started

### Prerequisites
- Docker & Docker Compose
- A Google Cloud project with:
  - OAuth 2.0 credentials (Web application)
  - Google Drive API enabled
  - Scopes: `openid`, `email`, `profile`, `drive.readonly`

### Setup
```bash
# 1. Clone and configure
cp .env.example .env
# Edit .env with your Google Client ID, secret, and a JWT secret

# 2. Start everything
docker compose up --build -d

# 3. Open the app
open http://localhost:3000
```

### Ports
| Service | URL |
|---------|-----|
| Frontend | `http://localhost:3000` |
| Backend API | `http://localhost:8080` |
| PostgreSQL | `localhost:5432` |
| Redis | `localhost:6379` |

## API Overview

All endpoints under `/api/`. Auth required unless noted.

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/auth/google` | Exchange Google token for app JWT *(no auth)* |
| `GET` | `/api/accounts` | List linked Google accounts |
| `POST` | `/api/accounts` | Link a new Google account |
| `DELETE` | `/api/accounts/:id` | Unlink an account |
| `GET` | `/api/courses` | List courses (Drive top-level folders) |
| `GET` | `/api/courses/:id/sections` | List sections (subfolders) |
| `GET` | `/api/courses/:id/sections/:sid/lessons` | List lessons (video files) |
| `GET` | `/api/lessons/:id/embed` | Get video embed URL |
| `GET/PUT` | `/api/progress/:lessonId` | Read/update lesson progress |
| `GET/POST/PUT/DELETE` | `/api/notes` | CRUD notes |
| `GET/POST/DELETE` | `/api/bookmarks` | CRUD bookmarks |

## License

MIT