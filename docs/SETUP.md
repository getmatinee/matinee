# goFlix Setup Guide

## Prerequisites

- Docker and Docker Compose (recommended)
- OR Go 1.21+ and Node.js 20+ for manual setup
- PostgreSQL 14+ (if not using Docker)
- Media files organized in a directory

## Quick Start with Docker

1. **Clone and navigate to the project:**
```bash
cd goflix
```

2. **Create environment file:**
```bash
printf 'JWT_SECRET=%s\n' "$(openssl rand -hex 32)" >> .env
```

3. **Start services:**
```bash
docker-compose up -d
```

4. **Access the application:**
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080/api
- PostgreSQL: localhost:5432

5. **First-run admin setup:**
- Navigate to http://localhost:3000/login
- The UI automatically switches to the “Create Admin Account” form until an administrator exists

## Manual Setup

### Backend Setup

1. **Navigate to backend directory:**
```bash
cd backend
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Set up PostgreSQL:**
```sql
CREATE DATABASE goflix;
CREATE USER goflix WITH PASSWORD 'goflix';
GRANT ALL PRIVILEGES ON DATABASE goflix TO goflix;
```

4. **Set environment variables:**
```bash
export DATABASE_URL="postgres://goflix:goflix@localhost:5432/goflix?sslmode=disable"
export JWT_SECRET="your-secret-key"
export MEDIA_PATH="/path/to/your/media"
export PORT="8080"
```

5. **Run migrations and start server:**
```bash
go run cmd/server/main.go
```

### Frontend Setup

1. **Navigate to frontend directory:**
```bash
cd frontend
```

2. **Install dependencies:**
```bash
npm ci
```

3. **Set environment variables:**
```bash
export NEXT_PUBLIC_API_URL="http://localhost:8080/api"
```

4. **Start development server:**
```bash
npm run dev
```

## Adding Media

### Option 1: Library wizard (recommended)

1. Login as an administrator and open **Settings → Libraries**.
2. Click **Add Library** and complete the three steps:
   - Choose the library type (Movies, TV, Music, Photos, Other).
   - Provide a display name and metadata language.
   - Add one or more absolute folder paths (must be reachable from the backend container, e.g. `/media/movies`).
3. Save the library to queue a background scan.

### Option 2: Manual API ingestion

Still useful for automation or scripting.

```bash
curl -X POST http://localhost:8080/api/media \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "library_id": "uuid-of-library",
    "title": "Example Movie",
    "overview": "A great movie",
    "media_type": "movie",
    "release_date": "2024-01-01"
  }'
```

Then attach files to the title.

```bash
curl -X POST http://localhost:8080/api/media/<media-id>/files \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "file_path": "movies/example.mp4",
    "mime_type": "video/mp4"
  }'
```

## Configuration

### Environment Variables

- `DATABASE_URL`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for JWT tokens (use a strong random string)
- `MEDIA_PATH`: Absolute path to your media files directory
- `PORT`: Backend server port (default: 8080)
- `CORS_ORIGIN`: Allowed CORS origin (default: http://localhost:3000)

### Media Directory Structure

Organize your media files as follows:

```
/media
  /movies
    movie1.mp4
    movie2.mp4
  /tv
    series1
      season1
        episode1.mp4
        episode2.mp4
  /documentaries
    doc1.mp4
```

## Troubleshooting

### Database Connection Issues

- Ensure PostgreSQL is running
- Check connection string format
- Verify database and user exist

### Media Not Playing

- Verify file paths in database match actual file locations
- Check file permissions
- Ensure MEDIA_PATH environment variable is set correctly

### CORS Errors

- Update CORS_ORIGIN in backend configuration
- Ensure frontend URL matches CORS_ORIGIN

## Production Deployment

1. **Use strong JWT_SECRET:**
```bash
openssl rand -base64 32
```

2. **Set up reverse proxy (nginx):**
```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:3000;
    }

    location /api {
        proxy_pass http://localhost:8080;
    }
}
```

3. **Enable HTTPS with Let's Encrypt**

4. **Set up database backups**

5. **Configure firewall rules**

## Next Steps

- Set up media scanning automation
- Configure parental controls
- Create user profiles
- Add media to your library
- Explore the responsive interface
