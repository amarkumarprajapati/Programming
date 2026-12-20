# 05 — Exceptions, Context Managers, Files & Modules

> Clean error handling, deterministic resource cleanup (`with`), modern `pathlib` file I/O, and proper module structure separate toy scripts from production Python.

---

## Exception Hierarchy (Simplified)

```text
BaseException
 ├── SystemExit, KeyboardInterrupt, GeneratorExit   (do NOT catch casually)
 └── Exception                                       (base for app errors)
      ├── ValueError, TypeError
      ├── KeyError, IndexError, AttributeError
      ├── ZeroDivisionError
      ├── OSError -> FileNotFoundError, PermissionError
      └── RuntimeError, NotImplementedError
```

Always catch **specific exceptions**, never a bare `except:`.

---

## `try` / `except` / `else` / `finally`

```python
def parse_positive(raw: str) -> int:
    try:
        value = int(raw)
    except ValueError as exc:
        raise ValueError(f"Expected an integer, got {raw!r}") from exc
    else:
        # Runs ONLY if no exception occurred in try
        if value <= 0:
            raise ValueError("Value must be positive")
        return value
    finally:
        # ALWAYS runs (even if return/raise executed)
        ...
```

- `raise ... from exc` preserves the original cause in the traceback (**exception chaining**).
- `raise` alone inside `except` re-raises the active exception unchanged.

### Custom Exceptions
```python
class AppError(Exception):
    """Base exception for this application."""

class ConfigError(AppError):
    """Raised when configuration is invalid."""
```

---

## Context Managers (`with`)

Guarantees cleanup (closing files, releasing locks, rolling back transactions) even when an exception is raised.

```python
# Function-based context manager using contextlib
from contextlib import contextmanager
import time

@contextmanager
def timer(label: str):
    start = time.perf_counter()
    try:
        yield
    finally:
        print(f"{label}: {(time.perf_counter() - start) * 1000:.2f} ms")

with timer("work"):
    sum(range(100_000))
```

Multiple context managers can be opened in one `with`:
```python
with open("in.txt", encoding="utf-8") as src, open("out.txt", "w", encoding="utf-8") as dst:
    dst.write(src.read())
```

---

## File I/O with `pathlib` (Preferred over `os.path`)

```python
from pathlib import Path

path = Path("data") / "notes.txt"

# Quick read/write (UTF-8 explicitly!)
path.parent.mkdir(parents=True, exist_ok=True)
path.write_text("Hello, Python!\n", encoding="utf-8")
content = path.read_text(encoding="utf-8")

# Streaming large files line by line (O(1) memory)
with path.open("r", encoding="utf-8") as f:
    for line in f:
        print(line.rstrip("\n"))

# Useful Path helpers
path.exists(), path.is_file(), path.stem, path.suffix, path.resolve()
```

### JSON & CSV
```python
import json
import csv

# JSON
data = {"name": "Asha", "scores": [90, 95]}
text = json.dumps(data, indent=2)
parsed = json.loads(text)

# CSV
with open("people.csv", "w", newline="", encoding="utf-8") as f:
    writer = csv.DictWriter(f, fieldnames=["name", "role"])
    writer.writeheader()
    writer.writerow({"name": "Asha", "role": "dev"})
```

---

## Modules, Packages & `__name__ == "__main__"`

- **Module:** any `.py` file.
- **Package:** a directory containing modules (and optionally `__init__.py`).
- **Import once:** Python caches imported modules in `sys.modules`.

```python
# helper.py
def greet(name: str) -> str:
    return f"Hi, {name}"

if __name__ == "__main__":
    # Runs only when executed directly: python helper.py
    # Does NOT run when imported by another file.
    print(greet("world"))
```

### Import Order Convention (PEP 8)
1. Standard library (`import json`, `from pathlib import Path`)
2. Third-party packages (`import pytest`, `import requests`)
3. Local project imports (`from .utils import helper`)

Avoid wildcard imports (`from module import *`).

---

## Virtual Environments & Packages

Isolate project dependencies so projects never conflict:

```powershell
# Create a virtual environment
python -m venv .venv

# Activate (PowerShell)
.venv\Scripts\Activate.ps1

# Install & freeze dependencies
pip install pytest
pip freeze > requirements.txt
pip install -r requirements.txt
```

Modern Python projects define metadata and dependencies in `pyproject.toml`.

---

## Quick Practice

1. Write a function `read_json_safe(path: Path) -> dict | None` that handles both `FileNotFoundError` and `json.JSONDecodeError`.
2. When does the `else` block of a `try/except/else/finally` run?
3. Why should you always pass `encoding="utf-8"` when reading/writing text files on Windows?
