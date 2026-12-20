# 04 — Auth, Middleware, Signals & Security

> Django ships strong security defaults out of the box — understanding how auth, middleware, and security headers work keeps production APIs locked down.

---

## Custom User Model

Set `AUTH_USER_MODEL = "accounts.User"` **before your very first migration**. Changing it mid-project is painful.

```python
from django.contrib.auth.models import AbstractUser
from django.db import models

class User(AbstractUser):
    email = models.EmailField(unique=True)
    USERNAME_FIELD = "email"
    REQUIRED_FIELDS = ["username"]
```

---

## Authentication Strategies

| Strategy | Best For | Package / Built-in |
| --- | --- | --- |
| Session cookies | Server-rendered web apps, same-origin SPAs | Built-in `SessionMiddleware` |
| JWT (access + refresh) | Mobile apps, decoupled SPAs, microservices | `djangorestframework-simplejwt` |
| API Keys / Tokens | Machine-to-machine integrations | Custom auth class / hashed token table |

Passwords are automatically hashed (PBKDF2 by default; **Argon2** recommended via `argon2-cffi`).

---

## Middleware

Middleware runs on **every request and response**, in list order on request and reverse order on response.

```python
import time
import logging

logger = logging.getLogger(__name__)

class RequestTimingMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        start = time.perf_counter()
        response = self.get_response(request)
        ms = (time.perf_counter() - start) * 1000
        logger.info("%s %s -> %d (%.1f ms)", request.method, request.path, response.status_code, ms)
        response["X-Response-Time-Ms"] = f"{ms:.1f}"
        return response
```

---

## Signals (Use Sparingly)

Signals (`pre_save`, `post_save`, `pre_delete`, `post_delete`) trigger callbacks when model events occur.

```python
from django.db.models.signals import post_save
from django.dispatch import receiver
from .models import User, Profile

@receiver(post_save, sender=User)
def create_profile(sender, instance, created, **kwargs):
    if created:
        Profile.objects.create(user=instance)
```

> **Caution:** signals make control flow implicit and are bypassed by `bulk_create()` and `.update()`. Prefer explicit service-layer functions for important business logic.

---

## Security Built-ins & Production Checklist

- **SQL Injection:** protected when using the ORM (never format user input into `raw()` SQL).
- **XSS:** templates auto-escape HTML; sanitize any user HTML before marking `safe`.
- **CSRF:** enabled via `CsrfViewMiddleware` for cookie/session-authenticated requests.
- **CORS:** install `django-cors-headers` and allow explicit origins (never `*` with credentials).
- **HTTPS & Cookies:**
  ```python
  SECURE_SSL_REDIRECT = True
  SESSION_COOKIE_SECURE = True
  CSRF_COOKIE_SECURE = True
  SECURE_HSTS_SECONDS = 31536000
  SECURE_CONTENT_TYPE_NOSNIFF = True
  X_FRAME_OPTIONS = "DENY"
  ```
- **Secrets:** load `SECRET_KEY` and DB credentials from environment variables; never commit `.env`.
- Run `python manage.py check --deploy` to catch misconfigurations automatically.
