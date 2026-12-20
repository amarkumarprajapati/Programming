# 05 — Testing, Performance, Deployment & Interview Prep

> How to test Django apps reliably, scale reads/background work, deploy cleanly, and answer common Django interview questions.

---

## Testing (`TestCase`, `APITestCase`, `pytest-django`)

Django runs tests inside an isolated test database and rolls back each test in a transaction.

```python
from rest_framework import status
from rest_framework.test import APITestCase
from django.contrib.auth import get_user_model
from .models import Task

User = get_user_model()

class TaskAPITests(APITestCase):
    def setUp(self):
        self.user = User.objects.create_user(username="asha", password="secret")
        self.client.force_authenticate(user=self.user)

    def test_create_and_list_task(self):
        res = self.client.post("/api/tasks/", {"title": "Ship API"})
        self.assertEqual(res.status_code, status.HTTP_201_CREATED)

        res = self.client.get("/api/tasks/")
        self.assertEqual(res.status_code, status.HTTP_200_OK)
        self.assertEqual(len(res.data["results"]), 1)
```

- Assert query counts with `self.assertNumQueries(2)` to catch N+1 regressions!
- Run with `python manage.py test` or `pytest`.

---

## Caching & Background Tasks

### Redis Caching
```python
from django.core.cache import cache

def get_dashboard_stats(user_id: int) -> dict:
    key = f"stats:{user_id}"
    data = cache.get(key)
    if data is None:
        data = compute_stats(user_id)
        cache.set(key, data, timeout=300)   # 5 minutes
    return data
```

### Async Jobs with Celery + Redis
Offload slow tasks (emails, PDFs, webhooks, imports) so HTTP requests stay fast:
```python
from celery import shared_task

@shared_task(bind=True, max_retries=3)
def send_welcome_email(self, user_id: int):
    ...

# Trigger asynchronously from a view / service:
send_welcome_email.delay(user.id)
```

---

## Performance Checklist

1. Fix N+1 queries (`select_related`, `prefetch_related`).
2. Fetch only needed columns with `.only()` / `.defer()` / `.values()`.
3. Add DB indexes on frequently filtered/sorted/joined columns.
4. Use `bulk_create`, `bulk_update`, and `.update()` instead of saving in loops.
5. Add **Redis** caching + connection pooling (`CONN_MAX_AGE`).
6. Inspect slow queries with `django-debug-toolbar` (dev) or PostgreSQL `EXPLAIN ANALYZE`.

---

## Production Deployment

```text
Internet → Nginx / Load Balancer (TLS, static files)
              ↓
       Gunicorn (WSGI) or Uvicorn (ASGI) workers
              ↓
       Django App  ⇄  PostgreSQL  +  Redis  +  Celery Workers
```

- Collect static assets (`python manage.py collectstatic`) and serve via CDN or `WhiteNoise`.
- Always run `DEBUG = False`, explicit `ALLOWED_HOSTS`, and health check endpoints (`/health`).

---

## Top Django Interview Questions

1. **MVT vs MVC?** In Django, the **View** is the controller (business logic) and the **Template** is the presentation layer.
2. **`select_related` vs `prefetch_related`?** `select_related` uses a SQL `JOIN` (FK / OneToOne); `prefetch_related` executes a separate `IN` query and joins in Python (M2M / reverse FK).
3. **Why are QuerySets lazy?** Chaining filters builds one SQL query; the DB is hit only on evaluation.
4. **How do you prevent N+1?** `select_related`, `prefetch_related`, and `assertNumQueries` in tests.
5. **What happens if you modify a model without `makemigrations`?** The DB schema stays out of sync, causing runtime `OperationalError`/`ProgrammingError`.
6. **Why set a custom User model early?** Foreign keys across built-in apps and migrations reference `AUTH_USER_MODEL` from migration `0001`.
7. **WSGI vs ASGI?** WSGI is synchronous (one request per worker thread); ASGI supports async I/O, WebSockets, and long-lived connections.
8. **How do you secure a Django API?** Env secrets, `DEBUG=False`, ORM (no raw SQL interpolation), CSRF/CORS, DRF auth/permissions, `get_queryset()` user scoping, throttling, and `check --deploy`.
