# 02 — Pydantic v2 & Dependency Injection

> Mastering **Pydantic v2 schemas** and **`Depends()`** is the core skill that makes FastAPI code clean, reusable, type-safe, and easy to test.

---

## Pydantic v2 Schemas

```python
from pydantic import BaseModel, ConfigDict, Field, field_validator, model_validator

class UserCreate(BaseModel):
    email: str = Field(max_length=255)
    password: str = Field(min_length=8)
    password_confirm: str

    @field_validator("email")
    @classmethod
    def normalize_email(cls, v: str) -> str:
        return v.strip().casefold()

    @model_validator(mode="after")
    def passwords_match(self):
        if self.password != self.password_confirm:
            raise ValueError("Passwords do not match")
        return self

class UserOut(BaseModel):
    model_config = ConfigDict(from_attributes=True)  # serialize ORM objects directly!
    id: int
    email: str
```

- `model.model_dump()` — convert to `dict` (use `exclude_unset=True` for partial `PATCH` updates!).
- `model.model_dump_json()` — fast Rust-powered JSON serialization.
- `Model.model_validate(obj)` — validate from dict or ORM object.

---

## Environment Config with `pydantic-settings`

```python
from functools import lru_cache
from pydantic_settings import BaseSettings, SettingsConfigDict

class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8")

    app_name: str = "Task API"
    database_url: str
    jwt_secret: str
    debug: bool = False

@lru_cache
def get_settings() -> Settings:
    return Settings()
```

Fail fast at startup if required environment variables are missing or malformed.

---

## Dependency Injection with `Depends`

FastAPI automatically resolves dependencies, caches their result within a single request, and runs cleanup code after `yield`.

```python
from collections.abc import AsyncIterator
from typing import Annotated
from fastapi import Depends, Query

# 1. Reusable pagination dependency
class Pagination:
    def __init__(
        self,
        offset: int = Query(default=0, ge=0),
        limit: int = Query(default=20, ge=1, le=100),
    ):
        self.offset = offset
        self.limit = limit

PaginationDep = Annotated[Pagination, Depends()]

# 2. Resource with cleanup via yield
async def get_db() -> AsyncIterator[object]:
    session = create_session()
    try:
        yield session
    finally:
        await session.close()

DbDep = Annotated[object, Depends(get_db)]

@app.get("/tasks")
async def list_tasks(db: DbDep, page: PaginationDep):
    return {"offset": page.offset, "limit": page.limit}
```

### Nested Dependencies
A dependency can depend on other dependencies — forming a clean chain:
`oauth2_scheme` → `decode_token` → `get_current_user(db, token)` → `require_admin(user)`.

### Overriding Dependencies in Tests
```python
app.dependency_overrides[get_db] = override_get_db
```
Swap real databases or external APIs with fakes/in-memory stores with zero monkeypatching.

---

## Quick Recap

- Use **separate schemas** for `Create`, `Update` (`exclude_unset=True`), and `Out` (with `from_attributes=True`).
- Use `Annotated[T, Depends(...)]` aliases to avoid repeating dependency signatures across routes.
- Dependencies with `yield` guarantee cleanup even if the route raises an exception.
