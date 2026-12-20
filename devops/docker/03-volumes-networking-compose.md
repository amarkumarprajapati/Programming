# Docker — 03: Volumes, Networking & Compose

## Persistent Storage
- **Named volume** (`-v pgdata:/var/lib/postgresql/data`): managed by Docker — best for databases.
- **Bind mount** (`-v ./src:/app/src`): maps a host directory directly — best for local dev hot-reload.

## Networking
- **User-defined `bridge`:** automatic DNS by service/container name (`http://db:5432`).
- **`host`:** shares host network stack (no port isolation).
- **`none`:** no network access.

## Docker Compose Example
```yaml
services:
  api:
    build: .
    ports:
      - "8000:8000"
    env_file: .env
    depends_on:
      db:
        condition: service_healthy
    restart: unless-stopped

  db:
    image: postgres:17-alpine
    environment:
      POSTGRES_DB: app
      POSTGRES_USER: app
      POSTGRES_PASSWORD: secret
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U app"]
      interval: 5s
      timeout: 3s
      retries: 5

volumes:
  pgdata:
```

## Daily Commands
```powershell
docker compose up -d --build
docker compose logs -f api
docker compose exec api /bin/sh
docker compose down -v
docker system prune -af
```
