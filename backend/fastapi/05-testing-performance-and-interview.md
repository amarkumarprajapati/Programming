# 05 — Testing, Background Tasks, Deployment & Interview Prep

> Complete guide to testing sync and async FastAPI endpoints, offloading background work, deploying with Docker/Uvicorn, and acing FastAPI interviews.

---

## Testing (`TestClient` & `httpx.AsyncClient`)

```python
# Sync test with TestClient (great for most endpoints)
from fastapi.testclient import TestClient
from app.main import app

client = TestClient(app)

def test_create_task_validation():
    res = client.post("/api/v1/tasks", json={"title": ""})
    assert res.status_code == 422

# Override DB or auth dependencies cleanly
def test_with_fake_db():
    app.dependency_overrides[get_session] = fake_session
    try:
        res = client.get("/api/v1/tasks")
        assert res.status_code == 200
    finally:
        app.dependency_overrides.clear()
```

For full async end-to-end tests:
```python
import pytest
from httpx import ASGITransport, AsyncClient

@pytest.mark.anyio
async def test_health_async():
    transport = ASGITransport(app=app)
    async with AsyncClient(transport=transport, base_url="http://test") as ac:
        res = await ac.get("/health")
    assert res.status_code == 200
```

---

## Background Tasks vs Task Queues

- **`BackgroundTasks`** (built-in): runs in the same process right after returning the response. Good for lightweight, fire-and-forget work (audit logs, simple notifications).
  ```python
  from fastapi import BackgroundTasks

  @app.post("/signup")
  async def signup(bg: BackgroundTasks):
      bg.add_task(send_welcome_email, "user@example.com")
      return {"status": "created"}
  ```
- **Celery / ARQ / Dramatiq + Redis:** use when jobs need **retries, scheduling, durability, or heavy CPU** (survives container restarts).

---

## WebSockets (Built-in)

```python
from fastapi import WebSocket, WebSocketDisconnect

@app.websocket("/ws")
async def websocket_endpoint(ws: WebSocket):
    await ws.accept()
    try:
        while True:
            data = await ws.receive_text()
            await ws.send_text(f"Echo: {data}")
    except WebSocketDisconnect:
        pass
```

---

## Deployment

```dockerfile
FROM python:3.13-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY app ./app
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000", "--workers", "4"]
```

- Run **Uvicorn** (or **Gunicorn** with `uvicorn.workers.UvicornWorker`) behind Nginx / Traefik / cloud load balancer.
- Expose `/health` (liveness) and `/ready` (DB/Redis connectivity) endpoints.
- Configure structured JSON logging and correlation/request IDs.

---

## Django vs FastAPI — Quick Comparison

| Factor | Django (+ DRF) | FastAPI |
| --- | --- | --- |
| Philosophy | Batteries included | Minimal, composable |
| Best for | Full web apps, admin panels, CMS, monoliths | High-throughput APIs, microservices, AI/ML serving |
| ORM & Migrations | Built-in | Bring your own (SQLAlchemy + Alembic) |
| Admin Panel | Built-in | None built-in |
| Validation & Docs | DRF serializers + `drf-spectacular` | Native Pydantic v2 + OpenAPI |
| Async Support | Good & improving | Native, async-first |

---

## Top FastAPI Interview Questions

1. **What powers FastAPI under the hood?** **Starlette** (ASGI web framework) + **Pydantic v2** (validation/serialization).
2. **`async def` vs `def` route?** `async def` runs on the event loop; `def` runs in a threadpool so blocking code doesn't freeze concurrent requests.
3. **Why use `Depends` instead of importing a session directly?** Request-scoped lifecycle (`yield` cleanup), per-request caching, composability, and clean test overrides (`dependency_overrides`).
4. **How do you prevent `MissingGreenlet` in async SQLAlchemy?** Set `expire_on_commit=False` and eagerly load relationships with `selectinload()` / `joinedload()`.
5. **Difference between `BackgroundTasks` and Celery?** `BackgroundTasks` runs in-process with no retry/persistence; Celery uses an external broker (Redis/RabbitMQ) for durable, distributed, retried jobs.
6. **How do you avoid leaking sensitive fields in responses?** Always define explicit `response_model` output schemas (never return raw ORM objects).
7. **What replaced `@app.on_event`?** The `lifespan` async context manager passed to `FastAPI(lifespan=lifespan)`.
