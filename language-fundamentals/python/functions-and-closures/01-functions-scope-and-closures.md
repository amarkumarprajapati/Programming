# 03 — Functions, Scope, Closures & Decorators

> In Python, functions are **first-class objects**: they can be assigned to variables, passed as arguments, returned from other functions, and stored in containers.

---

## Defining Functions & Parameters

```python
def greet(name: str, greeting: str = "Hello") -> str:
    """Return a formatted greeting."""          # docstring
    return f"{greeting}, {name}!"

greet("Asha")                   # positional
greet(greeting="Hi", name="Dev")# keyword
```

### Parameter Kinds: `/`, `*`, `*args`, `**kwargs`

```python
def configure(host, /, port=8080, *args, debug=False, **kwargs):
    # host   : positional-ONLY (before /)
    # port   : positional or keyword
    # args   : tuple of extra positional arguments
    # debug  : keyword-ONLY (after * or *args)
    # kwargs : dict of extra keyword arguments
    return host, port, args, debug, kwargs
```

### Argument Unpacking at Call Site
```python
def add(a, b, c):
    return a + b + c

nums = [1, 2, 3]
mapping = {"a": 1, "b": 2, "c": 3}
add(*nums)      # 6
add(**mapping)  # 6
```

---

## The Mutable Default Argument Gotcha

Default parameter values are evaluated **once at function definition time**, not on each call.

```python
# BAD — all calls share the same list!
def add_item_buggy(item, bucket=[]):
    bucket.append(item)
    return bucket

add_item_buggy(1)   # [1]
add_item_buggy(2)   # [1, 2]  <-- unexpected!

# GOOD — use None as a sentinel
def add_item(item, bucket: list | None = None) -> list:
    if bucket is None:
        bucket = []
    bucket.append(item)
    return bucket
```

---

## Scope & the LEGB Rule

Python resolves names in this order:
1. **L**ocal — inside the current function
2. **E**nclosing — inside any enclosing (outer) function
3. **G**lobal — module-level scope
4. **B**uilt-in — `len`, `range`, `print`, etc.

```python
x = "global"

def outer():
    x = "enclosing"
    def inner():
        x = "local"
        print(x)    # "local"
    inner()
    print(x)        # "enclosing"
```

### `global` and `nonlocal`
```python
def make_counter():
    count = 0
    def inc():
        nonlocal count      # rebind variable in enclosing scope
        count += 1
        return count
    return inc
```
Prefer returning values or using classes/objects instead of mutating `global` state.

---

## Lambda Functions

Small anonymous single-expression functions — great for short `key=` callbacks.

```python
words = ["banana", "pie", "apple"]
sorted(words, key=lambda w: (len(w), w))   # ['pie', 'apple', 'banana']
```

If logic needs multiple lines or a name, use `def`.

---

## Closures

A closure is a function that remembers variables from its enclosing scope even after the outer function has returned.

```python
def multiplier(factor: int):
    def multiply(value: int) -> int:
        return value * factor   # captures `factor`
    return multiply

double = multiplier(2)
triple = multiplier(3)
double(5)   # 10
triple(5)   # 15
```

> **Late-binding gotcha:** closures capture the **variable**, not its value at creation time.
> ```python
> fns = [lambda: i for i in range(3)]
> [f() for f in fns]           # [2, 2, 2] — all see final i!
> fns_fixed = [lambda i=i: i for i in range(3)]
> [f() for f in fns_fixed]     # [0, 1, 2]
> ```

---

## Decorators

A decorator takes a function and returns a new function that wraps or extends its behavior. Always use `@functools.wraps(func)` to preserve `__name__`, `__doc__`, and metadata.

```python
import functools
import time

def timed(func):
    @functools.wraps(func)
    def wrapper(*args, **kwargs):
        start = time.perf_counter()
        try:
            return func(*args, **kwargs)
        finally:
            elapsed = (time.perf_counter() - start) * 1000
            print(f"{func.__name__} took {elapsed:.2f} ms")
    return wrapper

@timed
def compute(n: int) -> int:
    return sum(range(n))
```

### Decorator with Arguments
```python
def repeat(times: int):
    def decorator(func):
        @functools.wraps(func)
        def wrapper(*args, **kwargs):
            result = None
            for _ in range(times):
                result = func(*args, **kwargs)
            return result
        return wrapper
    return decorator

@repeat(3)
def say_hi():
    print("hi")
```

### Built-in & Stdlib Decorators
- `@staticmethod`, `@classmethod`, `@property`
- `@functools.cache` / `@functools.lru_cache(maxsize=128)` (memoization)
- `@dataclasses.dataclass`
- `@abstractmethod`

---

## Recursion & Memoization

Python does **not** optimize tail recursion; the default recursion limit is ~1000 (`sys.getrecursionlimit()`).

```python
from functools import cache

@cache
def fib(n: int) -> int:
    if n < 2:
        return n
    return fib(n - 1) + fib(n - 2)
```

For very deep recursion, rewrite iteratively using an explicit stack.

---

## Type Hints (Modern Python 3.10+)

Type hints are **optional at runtime** (ignored by the interpreter) but checked by tools like `mypy`, `pyright`, and your IDE.

```python
from collections.abc import Callable, Iterable
from typing import TypeVar

T = TypeVar("T")

def first_match(items: Iterable[T], predicate: Callable[[T], bool]) -> T | None:
    for item in items:
        if predicate(item):
            return item
    return None
```

Python 3.10+ supports `X | Y` instead of `Union[X, Y]` / `Optional[X]`, and built-in generics `list[int]`, `dict[str, int]`, `tuple[int, ...]`.

---

## Quick Practice

1. Write a `@retry(max_attempts=3)` decorator that retries a failing function before re-raising the last exception.
2. Explain what `def f(a, /, b, *, c):` enforces on callers.
3. Convert a recursive factorial function to an iterative one.
