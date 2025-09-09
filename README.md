

# 1337b04rd - Anonymous Message Board

A modern, anonymous message board built with Go, featuring automatic user sessions with Rick & Morty character avatars, image uploads, threaded comments, and automatic post archival.

## Features

- **Anonymous Posting**: Users get random Rick & Morty character identities automatically
- **Image Uploads**: Support for image attachments via S3-compatible storage (MinIO)
- **Threaded Comments**: Nested comment system with replies
- **Automatic Archival**: Posts are automatically archived based on configurable timeouts
- **Session Management**: Cookie-based sessions with avatar persistence
- **Responsive Design**: Clean, modern web interface
- **Docker Ready**: Complete Docker Compose setup for easy deployment

## Architecture

This project follows Clean Architecture principles with clear separation of concerns:

```
1337b04rd/
├── cmd/                    # Application entry point
├── config/                 # Configuration management
├── internal/
│   ├── domain/            # Core business entities and interfaces
│   │   ├── models.go      # Business entities (Post, Comment, Session)
│   │   └── ports.go       # Interface contracts
│   ├── service/           # Business logic layer
│   └── adapters/          # External adapters
│       ├── handlers/      # HTTP handlers and middleware
│       ├── database/      # PostgreSQL repositories
│       ├── storage/       # S3/MinIO file storage
│       └── api/           # Rick & Morty API client
└── web/                   # Static files and templates
```

## Tech Stack

- **Backend**: Go 1.24
- **Database**: PostgreSQL 15
- **File Storage**: MinIO (S3-compatible)
- **External API**: Rick and Morty API
- **Frontend**: HTML templates with CSS
- **Containerization**: Docker & Docker Compose

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Git

### Running the Application

1. Clone the repository:
```bash
git clone <repository-url>
cd 1337b04rd
```

2. Start all services:
```bash
docker-compose up -d
```

3. Wait for all services to be healthy, then visit:
   - **Application**: http://localhost:8080
   - **MinIO Console**: http://localhost:9001 (admin/minioadmin)

The database will be automatically initialized with sample data.

## Configuration

The application is configured via environment variables with sensible defaults:

### Database Configuration
- `DB_HOST`: PostgreSQL host (default: localhost)
- `DB_PORT`: PostgreSQL port (default: 5432)
- `DB_USER`: Database username (default: leetboard)
- `DB_PASSWORD`: Database password (default: leetboard123)
- `DB_NAME`: Database name (default: leetboard)

### S3/MinIO Configuration
- `S3_ENDPOINT`: MinIO endpoint (default: localhost:9000)
- `S3_ACCESS_KEY`: Access key (default: minioadmin)
- `S3_SECRET_KEY`: Secret key (default: minioadmin)
- `S3_USE_SSL`: Use SSL for S3 (default: false)

### Session Configuration
- `SESSION_MAX_AGE`: Session duration in seconds (default: 604800 = 7 days)
- `SESSION_COOKIE_NAME`: Cookie name (default: leetboard_session)

### Cleanup Configuration
- `CLEANUP_INTERVAL`: How often to run cleanup (default: 5m)
- `POST_NO_COMMENTS_LIFETIME`: Archive posts without comments after (default: 10m)
- `POST_WITH_COMMENTS_LIFETIME`: Archive posts with comments after (default: 15m)

## Development

### Local Development Setup

1. Install Go 1.24+
2. Start dependencies:
```bash
docker-compose up postgres minio minio-setup -d
```

3. Run the application:
```bash
go run cmd/main.go --port 8080
```

### Building from Source

```bash
go build -o 1337b04rd cmd/main.go
./1337b04rd --port 8080
```

### Database Migrations

The database is automatically initialized using `init.sql`. For development, you can reset the database by removing the Docker volume:

```bash
docker-compose down -v
docker-compose up -d
```

## API Endpoints

### Web Routes
- `GET /` - Redirect to catalog
- `GET /catalog` - View all active posts
- `GET /archive` - View archived posts
- `GET /post/{id}` - View specific post with comments
- `GET /archive/post/{id}` - View archived post
- `GET /create-post` - Create post form
- `POST /create-post` - Submit new post

### Comment Routes
- `POST /comments/create` - Create new comment
- `POST /comments/reply` - Reply to existing comment

### Static Routes
- `/static/*` - Static assets (CSS, images, etc.)

## Key Features Explained

### Automatic User Sessions
- Users are automatically assigned Rick & Morty character identities
- No registration required - sessions are managed via cookies
- Unique avatars are distributed to avoid conflicts
- Custom usernames can be set per post/comment

### Post Lifecycle
1. **Active**: New posts appear in the catalog
2. **Automatic Archival**: Posts are moved to archive based on:
   - Posts without comments: archived after 10 minutes
   - Posts with comments: archived after 15 minutes
3. **Archived**: Read-only, no new comments allowed

### Image Uploads
- Images are uploaded to MinIO/S3 storage
- Automatic file naming and URL generation
- Support for common image formats

### Error Handling
- Custom error pages for 404, 500, etc.
- Graceful degradation when external services are unavailable
- Comprehensive logging for debugging

## Monitoring

The application provides structured JSON logging with:
- HTTP request/response logging
- Database operation logging
- External API call logging
- Error and performance metrics

## Security Considerations

- No user registration or authentication required
- Session tokens are cryptographically secure
- File uploads are validated and stored externally
- SQL injection protection via parameterized queries
- XSS protection in templates

## Created by batemirbe & kazhaiymb