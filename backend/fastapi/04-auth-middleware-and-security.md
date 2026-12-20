# 04 — Auth, Middleware, Lifespan & Security

> Clean auth dependencies, proper lifespan resource management, structured error handling, and strict CORS keep FastAPI services secure and predictable.

---

## Authentication: OAuth2 + JWT + Password Hashing

```python
from datetime import datetime, timedelta, timezone
import jwt
from fastapi import Depends, HTTPException, status
from fastapi.security import OAuth2PasswordBearer

SECRET_KEY = "load-from-env"
ALGORITHM = "HS256"
oauth2_scheme = OAuth2PasswordBearer(tokenUrl="/api/v1/auth/login")

def create_access_token(subject: str, expires_minutes: int = 30) -> str:
    now = datetime.now(timezone.utc)
    payload = {"sub": subject, "iat": now, "exp": now + timedelta(minutes=expires_minutes)}
    return jwt.encode(payload, SECRET_KEY, algorithm=ALGORITHM)

def get_current_user_id(token: str = Depends(oauth2_scheme)) -> str:
    try:
        payload = jwt.decode(token, SECRET_KEY, algorithms=[ALGORITHM])
        user_id = payload.get("sub")
        if not user_id:
            raise ValueError("Missing sub")
        return user_id
    except (jwt.PyJWTError, ValueError):
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Invalid or expired token",
            headers={"WWW-Authenticate": "Bearer"},
        )
```

Hash passwords with **Argon2** or **bcrypt** (`pwdlib[argon2]`) — never store plaintext or fast hashes (MD5/SHA256). Use short-lived access tokens + rotated refresh tokens stored securely (`HttpOnly` cookie or hashed DB record).

---

## Role-Based Authorization

```python
def require_roles(*allowed_roles: str):
    def dependency(user=Depends(get_current_user)):
        if user.role not in allowed_roles:
            raise HTTPException(status_code=status.HTTP_403_FORBIDDEN, detail="Forbidden")
        return user
    return dependency

@app.delete("/admin/users/{user_id}")
async def delete_user(user_id: int, _admin=Depends(require_roles("admin"))):
    ...
```

---

## Middleware & CORS

```python
import time
from fastapi import FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware

app = FastAPI()

app.add_middleware(
    CORSMiddleware,
    allow_origins=["http://localhost:3000"],   # explicit origins in production!
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

@app.middleware("http")
async def add_timing_header(request: Request, call_next):
    start = time.perf_counter()
    response = await call_next(request)
    response.headers["X-Process-Time-Ms"] = f"{(time.perf_counter() - start) * 1000:.1f}"
    return response
```

---

## Custom Exception Handlers

Return a consistent JSON error format across the entire API:

```python
from fastapi import Request
from fastapi.responses import JSONResponse

class DomainError(Exception):
    def __init__(self, code: str, message: str, status_code: int = 400):
        self.code = code
        self.message = message
        self.status_code = status_code

@app.exception_handler(DomainError)
async def domain_error_handler(request: Request, exc: DomainError):
    return JSONResponse(
        status_code=exc.status_code,
        content={"error": {"code": exc.code, "message": exc.message}},
    )
```

---

## Lifespan Events (Startup & Shutdown)

Replaces deprecated `@app.on_event("startup")` / `@app.on_event("shutdown")`:

```python
from contextlib import asynccontextmanager
import httpx
from fastapi import FastAPI

@asynccontextmanager
async def lifespan(app: FastAPI):
    app.state.http = httpx.AsyncClient(timeout=10.0)
    yield
    await app.state.http.aclose()

app = FastAPI(lifespan=lifespan)
```

---

## Security Checklist

- Load secrets from environment variables (`pydantic-settings`).
- Validate every request and response via Pydantic schemas (prevents mass assignment & data leaks).
- Enforce object-level ownership checks (`task.owner_id == current_user_id`) to prevent IDOR.
- Use parameterized SQLAlchemy queries (never string-interpolate user input).
- Add rate limiting (e.g., `slowapi` or reverse-proxy limits) on auth & expensive endpoints.
- Restrict CORS origins and disable `/docs` in production if the API is strictly internal.
