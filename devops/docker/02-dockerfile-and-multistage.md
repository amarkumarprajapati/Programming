# Docker — 02: Dockerfile & Multi-Stage Builds

## Production Multi-Stage Dockerfile (Python / FastAPI)

```dockerfile
# Stage 1: builder
FROM python:3.13-slim AS builder
WORKDIR /build
COPY requirements.txt .
RUN pip wheel --no-cache-dir --wheel-dir /wheels -r requirements.txt

# Stage 2: minimal runtime
FROM python:3.13-slim AS runtime
WORKDIR /app
RUN groupadd --system app && useradd --system --gid app app

COPY --from=builder /wheels /wheels
RUN pip install --no-cache-dir /wheels/* && rm -rf /wheels

COPY --chown=app:app app ./app
USER app

EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s CMD python -c "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8000/health')" || exit 1
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
```

## Key Rules
- Copy dependency manifests (`requirements.txt` / `package.json`) **before** source code to maximize layer caching.
- Always maintain a **`.dockerignore`** (`.venv`, `node_modules`, `.git`, `.env`, `__pycache__`).
- Pin base image tags (`python:3.13-slim`, not `:latest`).
- Run as a **non-root `USER`**.
- Never bake secrets into layers (`ENV SECRET=...` stays in image history!).
- Prefer exec form `CMD ["app", "arg"]` so PID 1 receives `SIGTERM` cleanly.

## `CMD` vs `ENTRYPOINT` / `COPY` vs `ADD`
- `CMD`: default command (overridden easily at `docker run`).
- `ENTRYPOINT`: fixed executable (`docker run` args append to it).
- `COPY`: explicit local copy (preferred over `ADD`, which also extracts tars / fetches URLs).
