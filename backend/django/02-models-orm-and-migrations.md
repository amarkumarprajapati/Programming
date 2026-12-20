# 02 — Models, ORM & Migrations

> Django's ORM lets you define database schemas as Python classes, generate versioned migrations, and compose lazy, SQL-safe queries.

---

## Models, Fields & Meta

```python
from django.conf import settings
from django.db import models

class Task(models.Model):
    class Priority(models.TextChoices):
        LOW = "low", "Low"
        MEDIUM = "medium", "Medium"
        HIGH = "high", "High"

    owner = models.ForeignKey(
        settings.AUTH_USER_MODEL,
        on_delete=models.CASCADE,
        related_name="tasks",
    )
    title = models.CharField(max_length=120)
    description = models.TextField(blank=True)
    priority = models.CharField(max_length=10, choices=Priority.choices, default=Priority.MEDIUM)
    completed = models.BooleanField(default=False)
    due_date = models.DateField(null=True, blank=True)
    tags = models.ManyToManyField("Tag", related_name="tasks", blank=True)
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)

    class Meta:
        ordering = ["-created_at"]
        indexes = [models.Index(fields=["owner", "completed"])]

    def __str__(self) -> str:
        return self.title
```

- `null=True` controls the **database** (`NULL` allowed).
- `blank=True` controls **validation/forms** (empty string allowed).
- Always avoid `null=True` on string fields (`CharField`, `TextField`) unless you specifically need to distinguish `NULL` from `""`.

---

## Relationships & `on_delete`

| Relation | Use Case |
| --- | --- |
| `ForeignKey` | Many-to-one (many tasks → one user) |
| `OneToOneField` | One-to-one extension (user → profile) |
| `ManyToManyField` | Many-to-many (tasks ↔ tags) |

Common `on_delete` behaviors: `CASCADE` (delete children), `PROTECT` (block delete), `SET_NULL` (requires `null=True`), `RESTRICT`.

---

## Migrations Workflow

```powershell
python manage.py makemigrations          # generate migration files
python manage.py migrate                 # apply pending migrations
python manage.py showmigrations          # see applied vs pending
python manage.py sqlmigrate tasks 0001   # inspect exact SQL
python manage.py migrate tasks 0001      # roll back to a specific migration
```

Commit migration files to Git and never edit an already-applied migration in production.

---

## QuerySets & Lazy Evaluation

QuerySets don't hit the database until **evaluated** (looping, `list()`, slicing with step, `len()`, `bool()`, `first()`).

```python
# Chain filters without hitting DB yet
qs = Task.objects.filter(completed=False).exclude(priority="low").order_by("due_date")

# Single-object lookups
task = Task.objects.get(pk=1)               # raises DoesNotExist / MultipleObjectsReturned
task = Task.objects.filter(pk=1).first()    # returns None if missing
exists = Task.objects.filter(title="Hi").exists()

# Q objects for OR / NOT logic
from django.db.models import Q
urgent = Task.objects.filter(Q(priority="high") | Q(completed=False))

# F expressions for atomic DB-level updates (prevents race conditions)
from django.db.models import F
Task.objects.filter(pk=1).update(priority_score=F("priority_score") + 1)

# Aggregation & Annotation
from django.db.models import Count
users = User.objects.annotate(open_tasks=Count("tasks", filter=Q(tasks__completed=False)))
```

---

## Solving the N+1 Query Problem

```python
# BAD: 1 query for tasks + N queries for owner
for t in Task.objects.all():
    print(t.owner.username)

# GOOD: SQL JOIN for ForeignKey / OneToOne (1 query total)
Task.objects.select_related("owner")

# GOOD: Separate IN query for ManyToMany / reverse FK (2 queries total)
Task.objects.prefetch_related("tags")

# Combine both when needed
Task.objects.select_related("owner").prefetch_related("tags")
```

---

## Transactions & Bulk Operations

```python
from django.db import transaction

with transaction.atomic():
    # Rolls back automatically if any exception escapes the block
    task = Task.objects.select_for_update().get(pk=1)
    task.completed = True
    task.save(update_fields=["completed", "updated_at"])

# Bulk operations (much faster than looping .save())
Task.objects.bulk_create([Task(title="A", owner=u), Task(title="B", owner=u)])
Task.objects.filter(completed=True).update(priority="low")
```

---

## Quick Recap

- `select_related` = **JOIN** (single-valued: `FK`, `OneToOne`).
- `prefetch_related` = **second `IN` query** (multi-valued: `M2M`, reverse `FK`).
- Always use `update_fields` on `.save()` and `transaction.atomic()` for multi-step writes.
