# AGENTS.md — AI Agent Context for CourseVault

This file gives AI coding agents the full context needed to work on this project.

## Project Identity

**CourseVault** is a personal course viewer that turns a user's Google Drive into a Udemy-style video learning platform. It is NOT a SaaS product — it's a self-hosted tool for personal use.

## Architecture at a Glance

```
┌─────────────┐     ┌──────────────┐     ┌────────────┐
│   Browser   │────▶│  Go API      │────▶│ PostgreSQL │
│  (fe/)      │     │  (be/)       │     │            │
│  HTML/JS    │     │  Gin + JWT   │     └────────────┘
│             │     │              │────▶┌────────────┐
└─────────────┘     │              │     │   Redis    │
       │            └──────┬───────┘     │  (cache)   │
       │                   │             └────────────┘
       │                   ▼
       │            ┌──────────────┐
       └───────────▶│ Google Drive  │
         (embed)    │ API v3       │
                    └──────────────┘
```

- **Frontend (`fe/`)** is vanilla HTML/CSS/JS. No framework, no build step, no node_modules.
- **Backend (`be/`)** is Go 1.22 with the Gin web framework. Clean architecture with `internal/` packages.
- **Database** is PostgreSQL 16 for persistent user data.
- **Cache** is Redis 7 for Drive folder structure (TTL 1 hour).
- **Everything runs in Docker Compose** — no external cloud infra.

## Core Domain Concepts

| Concept | Source | Description |
|---------|--------|-------------|
| **User** | PostgreSQL | A person using the app. Has email, name, avatar. |
| **Google Account** | PostgreSQL | A linked Google account. One user can have many. Stores OAuth tokens. |
| **Course** | Google Drive | A top-level folder in the user's Drive. |
| **Section** | Google Drive | A subfolder inside a course folder. |
| **Lesson** | Google Drive | A video file (`video/*` MIME type) inside a section folder. |
| **Progress** | PostgreSQL | Per-lesson playback position + completion status. |
| **Note** | PostgreSQL | Timestamped text note on a lesson. |
| **Bookmark** | PostgreSQL | Named timestamp on a lesson for quick navigation. |

Courses, sections, and lessons are **NOT stored in the database** — they come from the Google Drive API and are cached in Redis. Only user-generated data (progress, notes, bookmarks) lives in PostgreSQL.

## Auth Flow

1. Frontend uses **Google Identity Services SDK** → user signs in → gets a Google `id_token` + `access_token`
2. Frontend sends both tokens to `POST /api/auth/google`
3. Backend verifies the `id_token` with Google's public keys
4. Backend creates/updates the user and stores the `access_token` (needed for Drive API calls)
5. Backend mints an **app JWT** (HS256, 7-day expiry) and returns it
6. Frontend stores JWT **in memory only** (not localStorage) and sends it as `Authorization: Bearer <token>` on all subsequent requests

## Multi-Account Support

A user can link multiple Google accounts. Each account has its own Drive. When listing courses, the frontend lets the user pick which account's Drive to browse. The `account_id` is passed as a query parameter on Drive-related endpoints.

## Google Drive Mapping

```
Google Drive (for one account)
├── Machine Learning Specialization/      → Course
│   ├── 01 - Introduction/               → Section
│   │   ├── 01 - Welcome.mp4            → Lesson
│   │   └── 02 - What is ML.mp4         → Lesson
│   └── 02 - Linear Regression/          → Section
│       └── 01 - Model Representation.mp4 → Lesson
└── Web Development Bootcamp/             → Course
    └── ...
```

- Only **top-level folders** are courses
- Only **direct subfolders** of a course are sections
- Only **video files** (`mimeType starts with video/`) inside sections are lessons
- All other files/folders are ignored

## Video Playback

Videos are **not downloaded or proxied** through the backend. The frontend embeds them using Google Drive's built-in player:

```
https://drive.google.com/file/d/{fileId}/preview
```

This is rendered in an `<iframe>`. The user must have viewer access to the file in their Drive (which they do, since it's their own Drive).

## Backend Code Conventions

- **Language:** Go 1.22
- **Framework:** Gin (`github.com/gin-gonic/gin`)
- **ORM:** GORM v2 (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Redis client:** go-redis v9 (`github.com/redis/go-redis/v9`)
- **JWT:** golang-jwt v5 (`github.com/golang-jwt/jwt/v5`)
- **Google APIs:** `google.golang.org/api/drive/v3`, `google.golang.org/api/idtoken`
- **Config:** environment variables (no YAML/TOML config files)
- **Error handling:** return structured JSON `{"error": "message"}` via `ErrorResponse` DTO; all internal errors wrapped with `fmt.Errorf("context: %w", err)`
- **DTO pattern** — handlers use request/response DTOs, never domain models directly
- **No global state** — dependencies are injected via struct fields

### Directory Layout (`be/internal/`)

```
config/      → Config struct loaded from env vars
domain/      → GORM models with struct tags (no business logic)
handler/     → HTTP handlers + DTOs — parse request, call service, return DTO JSON
middleware/  → Gin middleware (JWT auth, CORS, logging, recovery)
repository/  → GORM queries (CRUD operations, errors wrapped with context)
service/     → Business logic (auth verification, Drive API, caching)
router/      → Route definitions and middleware wiring
```

### Naming Conventions
- Files: `snake_case.go`
- Packages: single lowercase word (`handler`, `service`, `repository`)
- Handler functions: `GetCourses`, `CreateNote`, `UpdateProgress`
- Repository functions: `FindUserByEmail`, `UpsertProgress`, `DeleteBookmark`

## Frontend Code Conventions

- **No framework** — vanilla JS with `fetch()` for API calls
- **No build step** — served as static files via nginx
- **No localStorage** — JWT lives in a JS variable, lost on page refresh (user re-authenticates)
- **CSS:** custom properties for theming, dark theme by default
- **UI style:** Udemy-inspired sidebar navigation, modern/premium feel

## Database Schema

Five tables:

```sql
users              (id UUID PK, email, name, avatar_url, created_at, updated_at)
google_accounts    (id UUID PK, user_id FK→users, google_id, email, access_token, refresh_token, token_expiry, created_at)
progress           (id UUID PK, user_id FK→users, account_id FK→google_accounts, drive_file_id, position_seconds, completed, updated_at)
notes              (id UUID PK, user_id FK→users, account_id FK→google_accounts, drive_file_id, timestamp_seconds, content, created_at, updated_at)
bookmarks          (id UUID PK, user_id FK→users, account_id FK→google_accounts, drive_file_id, title, timestamp_seconds, created_at)
```

Key indexes: `(user_id, drive_file_id)` on progress, notes, bookmarks for fast lookups.

## Redis Cache Strategy

- **Key pattern:** `drive:folders:<accountId>:<folderId>`
- **Value:** JSON-serialized array of folder/file metadata
- **TTL:** 1 hour
- **Invalidation:** time-based only (no manual invalidation)
- **Purpose:** avoid hitting Google Drive API rate limits on every page load

## Docker Compose Services

| Service | Image | Internal Port | External Port |
|---------|-------|---------------|---------------|
| `api` | Built from `./be/Dockerfile` | 8080 | 8080 |
| `postgres` | `postgres:16-alpine` | 5432 | 5432 |
| `redis` | `redis:7-alpine` | 6379 | 6379 |
| `fe` | `nginx:alpine` mounting `./fe/` | 80 | 3000 |

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `PORT` | No | `8080` | API server port |
| `DATABASE_URL` | Yes | — | PostgreSQL connection string |
| `REDIS_URL` | Yes | — | Redis connection string |
| `JWT_SECRET` | Yes | — | Secret for signing JWTs (HS256) |
| `GOOGLE_CLIENT_ID` | Yes | — | Google OAuth client ID |
| `CORS_ORIGIN` | No | `http://localhost:3000` | Allowed CORS origin |

## What NOT to Do

- **Don't add a JS framework** — this is intentionally vanilla HTML/JS
- **Don't import domain models in handlers** — use DTOs for request/response serialization
- **Don't return unwrapped errors** — always use `fmt.Errorf("context: %w", err)`
- **Don't proxy video streams** through the backend — use Drive embed URLs
- **Don't store Drive folder structures in PostgreSQL** — they belong in Redis cache
- **Don't use localStorage** for tokens — keep JWT in memory only
- **Don't add external cloud services** — everything runs in Docker Compose
