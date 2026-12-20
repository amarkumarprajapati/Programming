# 01 — Django Fundamentals & MVT

> Django follows **MVT (Model–View–Template)** and a "batteries-included" philosophy — giving you ORM, routing, auth, admin, forms, and security out of the box.

---

## Request–Response Lifecycle

```text
HTTP Request
   ↓
WSGI / ASGI Server (Gunicorn / Uvicorn)
   ↓
Middleware (request phase: security, session, auth, CORS)
   ↓
URL Resolver (config/urls.py → app/urls.py)
   ↓
View (FBV / CBV / DRF ViewSet)  ⇄  Model (ORM ⇄ Database)
   ↓
Template (HTML)  OR  JSON Response
   ↓
Middleware (response phase: headers, cookies, compression)
   ↓
HTTP Response
```

---

## Project vs App

- **Project (`config/`):** global settings, root URLs, WSGI/ASGI entry points.
- **App (`tasks/`, `users/`, `billing/`):** cohesive feature module with its own models, views, URLs, admin, migrations, and tests.
- Register every app in `INSTALLED_APPS` in `config/settings.py`.

---

## Settings & Environments

Keep secrets out of Git by reading environment variables:

```python
import os
from pathlib import Path

BASE_DIR = Path(__file__).resolve().parent.parent
SECRET_KEY = os.environ["DJANGO_SECRET_KEY"]
DEBUG = os.environ.get("DJANGO_DEBUG", "False") == "True"
ALLOWED_HOSTS = os.environ.get("DJANGO_ALLOWED_HOSTS", "localhost").split(",")
```

Common pattern: split settings into `base.py`, `dev.py`, and `prod.py` (or use `django-environ` / `pydantic-settings`).

---

## URL Routing

```python
# tasks/urls.py
from django.urls import path
from . import views

app_name = "tasks"
urlpatterns = [
    path("", views.task_list, name="list"),
    path("<int:pk>/", views.task_detail, name="detail"),
    path("slug/<slug:slug>/", views.task_by_slug, name="by-slug"),
]

# config/urls.py
from django.contrib import admin
from django.urls import include, path

urlpatterns = [
    path("admin/", admin.site.urls),
    path("api/tasks/", include("tasks.urls")),
]
```

Built-in path converters: `int`, `str`, `slug`, `uuid`, `path`. Use `reverse("tasks:detail", args=[1])` instead of hardcoding URLs.

---

## Function-Based Views (FBV) vs Class-Based Views (CBV)

```python
# FBV — explicit, simple, great for custom endpoints
from django.http import JsonResponse
from django.shortcuts import get_object_or_404
from .models import Task

def task_detail(request, pk: int):
    task = get_object_or_404(Task, pk=pk)
    return JsonResponse({"id": task.id, "title": task.title, "completed": task.completed})
```

```python
# CBV — reusable mixins & inheritance for standard CRUD
from django.views.generic import ListView
from .models import Task

class TaskListView(ListView):
    model = Task
    context_object_name = "tasks"
    template_name = "tasks/list.html"
```

---

## Templates & Django Admin

- **Templates:** auto-escape HTML by default (protects against XSS). Supports inheritance (`{% extends "base.html" %}`), loops, filters, and `{% csrf_token %}`.
- **Django Admin:** instant back-office UI for registered models.
  ```python
  from django.contrib import admin
  from .models import Task

  @admin.register(Task)
  class TaskAdmin(admin.ModelAdmin):
      list_display = ("id", "title", "completed")
      list_filter = ("completed",)
      search_fields = ("title",)
  ```

---

## Quick Recap

- **Project** holds global config; **Apps** hold domain logic.
- **WSGI** is for synchronous servers; **ASGI** adds async & WebSockets.
- **URL names** + `reverse()` decouple route strings from application code.
