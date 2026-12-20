# 01 — FastAPI Fundamentals & Routing

> FastAPI is built on **Starlette** (async ASGI web layer) and **Pydantic v2** (data validation & serialization). Type hints power parsing, validation, autocomplete, and OpenAPI docs automatically.

---

## Architecture

```text
HTTP / WebSocket Request
   ↓
ASGI Server (Uvicorn)
   ↓
Middleware (CORS, logging, timing, error handling)
   ↓
Router (APIRouter / path matching)
   ↓
Dependencies (Depends — DB session, auth, pagination)
   ↓
Path Operation (def or async def)  ⇄  Pydantic v2 Validation
   ↓
JSON Response + Auto OpenAPI (/docs, /redoc)
```

---

## Setup & Running

```powershell
python -m venv .venv
.venv\Scripts\Activate.ps1
pip install "fastapi[standard]"
fastapi dev app/main.py            # dev with auto-reload
# Production:
uvicorn app.main:app --host 0.0.0.0 --port 8000
```

Interactive docs are immediately available at:
- Swagger UI: `http://127.0.0.1:8000/docs`
- ReDoc: `http://127.0.0.1:8000/redoc`
- OpenAPI JSON: `http://127.0.0.1:8000/openapi.json`

---

## Parameters & Status Codes

FastAPI infers where each parameter comes from:
- **Path parameter:** matches `{name}` in the route path.
- **Query parameter:** scalar parameter not in path (`?completed=true&limit=20`).
- **Header / Cookie:** `Header()`, `Cookie()`.
- **Request body:** Pydantic `BaseModel` parameter (validated as JSON).

```python
from fastapi import APIRouter, HTTPException, Path, Query, status
from pydantic import BaseModel, Field

router = APIRouter(prefix="/api/v1/tasks", tags=["tasks"])

class TaskCreate(BaseModel):
    title: str = Field(min_length=2, max_length=120)
    completed: bool = False

class TaskOut(TaskCreate):
    id: int

@router.get("", response_model=list[TaskOut])
async def list_tasks(
    completed: bool | None = Query(default=None),
    limit: int = Query(default=20, ge=1, le=100),
):
    ...

@router.get("/{task_id}", response_model=TaskOut)
async def get_task(task_id: int = Path(ge=1)):
    raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="Task not found")

@router.post("", response_model=TaskOut, status_code=status.HTTP_201_CREATED)
async def create_task(payload: TaskCreate):
    ...
```

---

## Recommended Project Structure

```text
app/
├── main.py         # FastAPI instance, lifespan, middleware, router mounting
├── core/
│   ├── config.py   # pydantic-settings configuration
│   └── security.py # password hashing & JWT helpers
├── db/
│   ├── session.py  # async SQLAlchemy engine & get_session
│   └── models.py   # ORM models
├── schemas/        # Pydantic input/output models
├── routers/        # APIRouter modules (auth.py, tasks.py)
├── services/       # Business logic separated from HTTP layer
└── tests/          # pytest + TestClient / httpx.AsyncClient
```

Mount routers in `app/main.py`:
```python
from fastapi import FastAPI
from app.routers import tasks

app = FastAPI(title="Task API", version="1.0.0")
app.include_router(tasks.router)
```

---

## Quick Recap

- `APIRouter` keeps large APIs modular and versioned (`/api/v1/...`).
- Invalid payloads automatically return `422 Unprocessable Entity` with structured error details.
- Always declare explicit `response_model` (never leak internal DB columns like `password_hash`).
