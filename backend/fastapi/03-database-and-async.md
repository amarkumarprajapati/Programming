# 03 — Databases, SQLAlchemy 2.0 Async & Concurrency

> Understanding **`async def` vs `def`** and how to run **SQLAlchemy 2.0 + Alembic** cleanly is the difference between a blazing-fast FastAPI service and one that stalls under load.

---

## `async def` vs `def` Endpoints

| Declaration | Executed On | Use When |
| --- | --- | --- |
| `async def` | Main ASGI event loop | Calling non-blocking async libs (`httpx`, `asyncpg`, `SQLAlchemy AsyncSession`) |
| `def` (sync) | AnyIO worker threadpool | Calling blocking/sync libs (`requests`, sync SQLAlchemy, CPU/file libs) |

> **Critical trap:** calling blocking I/O (`time.sleep`, sync `requests.get`, sync DB driver) inside `async def` **freezes the entire event loop** for all concurrent users.

---

## SQLAlchemy 2.0 Async Setup

```python
from collections.abc import AsyncIterator
from sqlalchemy import ForeignKey, String
from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine
from sqlalchemy.orm import DeclarativeBase, Mapped, mapped_column, relationship

DATABASE_URL = "postgresql+asyncpg://user:pass@localhost:5432/app"
# For quick local dev: "sqlite+aiosqlite:///./app.db"

engine = create_async_engine(DATABASE_URL, pool_pre_ping=True)
SessionLocal = async_sessionmaker(engine, class_=AsyncSession, expire_on_commit=False)

class Base(DeclarativeBase):
    pass

class User(Base):
    __tablename__ = "users"
    id: Mapped[int] = mapped_column(primary_key=True)
    email: Mapped[str] = mapped_column(String(255), unique=True, index=True)
    tasks: Mapped[list["Task"]] = relationship(back_populates="owner")

class Task(Base):
    __tablename__ = "tasks"
    id: Mapped[int] = mapped_column(primary_key=True)
    title: Mapped[str] = mapped_column(String(120))
    completed: Mapped[bool] = mapped_column(default=False)
    owner_id: Mapped[int] = mapped_column(ForeignKey("users.id"), index=True)
    owner: Mapped[User] = relationship(back_populates="tasks")

async def get_session() -> AsyncIterator[AsyncSession]:
    async with SessionLocal() as session:
        yield session
```

> Always set `expire_on_commit=False` on async sessionmakers so accessing attributes after `await session.commit()` doesn't trigger implicit lazy loads (which raise `MissingGreenlet` in async mode).

---

## Async CRUD & Avoiding N+1

```python
from sqlalchemy import select
from sqlalchemy.orm import selectinload

# List with eager loading (prevents N+1 & MissingGreenlet!)
stmt = select(User).options(selectinload(User.tasks)).order_by(User.id)
result = await session.execute(stmt)
users = result.scalars().all()

# Create
task = Task(title="Learn SQLAlchemy", owner_id=user_id)
session.add(task)
await session.commit()
await session.refresh(task)

# Transaction rollback on failure
async with session.begin():
    ...   # auto-commits on success, auto-rolls back on exception
```

- `joinedload()` — SQL `JOIN` (best for many-to-one / one-to-one).
- `selectinload()` — separate `IN (...)` query (best for one-to-many / many-to-many).

---

## Alembic Migrations

```powershell
pip install alembic
alembic init -t async alembic
# Set target_metadata = Base.metadata in alembic/env.py
alembic revision --autogenerate -m "create users and tasks"
alembic upgrade head
alembic downgrade -1
```

Always review auto-generated migration scripts before running them in production.

---

## Quick Recap

- Use `async def` only with true async drivers; otherwise use `def`.
- Set `expire_on_commit=False` and eagerly load relationships (`selectinload` / `joinedload`).
- Always use Alembic for versioned schema migrations.
