# 03 — Django REST Framework (DRF)

> DRF is the standard toolkit for building production REST APIs on Django — providing serializers, viewsets, routers, pagination, filtering, auth, permissions, and throttling.

---

## Setup

```powershell
pip install djangorestframework drf-spectacular django-filter
```

Add `"rest_framework"`, `"django_filters"`, and `"drf_spectacular"` to `INSTALLED_APPS`.

---

## Serializers & Validation

Serializers convert model instances ↔ JSON and validate incoming payloads.

```python
from rest_framework import serializers
from .models import Task

class TaskSerializer(serializers.ModelSerializer):
    owner_username = serializers.ReadOnlyField(source="owner.username")

    class Meta:
        model = Task
        fields = ["id", "title", "description", "completed", "priority", "owner_username", "created_at"]
        read_only_fields = ["id", "created_at"]

    # Field-level validation
    def validate_title(self, value: str) -> str:
        cleaned = value.strip()
        if len(cleaned) < 2:
            raise serializers.ValidationError("Title must be at least 2 characters.")
        return cleaned

    # Object-level validation
    def validate(self, attrs: dict) -> dict:
        if attrs.get("completed") and attrs.get("priority") == "high":
            ...
        return attrs
```

Use separate `ReadSerializer` and `WriteSerializer` when nested reads differ from flat ID writes.

---

## Views: Choosing the Right Level of Abstraction

| Class | Control vs Boilerplate | Best For |
| --- | --- | --- |
| `@api_view` / `APIView` | Max control, more code | Custom actions, webhooks, aggregations |
| `GenericAPIView` + Mixins | Balanced | Standard CRUD with custom hooks |
| `ModelViewSet` | Minimal code | Rapid REST CRUD endpoints |

```python
from rest_framework import permissions, viewsets
from rest_framework.decorators import action
from rest_framework.response import Response
from .models import Task
from .serializers import TaskSerializer

class TaskViewSet(viewsets.ModelViewSet):
    serializer_class = TaskSerializer
    permission_classes = [permissions.IsAuthenticated]
    filterset_fields = ["completed", "priority"]
    search_fields = ["title", "description"]
    ordering_fields = ["created_at", "due_date"]

    def get_queryset(self):
        # Always scope to the current user (prevents IDOR!)
        return Task.objects.filter(owner=self.request.user).select_related("owner")

    def perform_create(self, serializer):
        serializer.save(owner=self.request.user)

    @action(detail=True, methods=["post"])
    def complete(self, request, pk=None):
        task = self.get_object()
        task.completed = True
        task.save(update_fields=["completed"])
        return Response(self.get_serializer(task).data)
```

```python
# tasks/urls.py
from rest_framework.routers import DefaultRouter
from .views import TaskViewSet

router = DefaultRouter()
router.register("tasks", TaskViewSet, basename="task")
urlpatterns = router.urls
```

---

## Pagination, Filtering & Throttling (`settings.py`)

```python
REST_FRAMEWORK = {
    "DEFAULT_AUTHENTICATION_CLASSES": [
        "rest_framework_simplejwt.authentication.JWTAuthentication",
    ],
    "DEFAULT_PERMISSION_CLASSES": [
        "rest_framework.permissions.IsAuthenticated",
    ],
    "DEFAULT_PAGINATION_CLASS": "rest_framework.pagination.PageNumberPagination",
    "PAGE_SIZE": 20,
    "DEFAULT_FILTER_BACKENDS": [
        "django_filters.rest_framework.DjangoFilterBackend",
        "rest_framework.filters.SearchFilter",
        "rest_framework.filters.OrderingFilter",
    ],
    "DEFAULT_THROTTLE_CLASSES": [
        "rest_framework.throttling.UserRateThrottle",
        "rest_framework.throttling.AnonRateThrottle",
    ],
    "DEFAULT_THROTTLE_RATES": {"user": "120/min", "anon": "30/min"},
    "DEFAULT_SCHEMA_CLASS": "drf_spectacular.openapi.AutoSchema",
}
```

> Prefer **cursor pagination** (`CursorPagination`) for very large tables or infinite-scroll feeds — avoids slow `OFFSET` scans.

---

## Custom Permissions

```python
from rest_framework.permissions import BasePermission

class IsOwner(BasePermission):
    def has_object_permission(self, request, view, obj) -> bool:
        return obj.owner_id == request.user.id
```

Note: `has_object_permission` runs only when `self.get_object()` is called (not on list views — always filter `get_queryset()` too).

---

## Quick Recap

- Scope `get_queryset()` to `request.user` to prevent unauthorized access (IDOR).
- Always use `select_related` / `prefetch_related` inside `get_queryset()`.
- Pair DRF with `drf-spectacular` for live OpenAPI/Swagger documentation.
