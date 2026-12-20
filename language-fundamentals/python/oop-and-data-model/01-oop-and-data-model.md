# 04 — OOP & the Python Data Model

> In Python, **everything is an object** — integers, functions, classes, and modules. Understanding classes, `@dataclass`, protocols, and dunder methods unlocks idiomatic Python.

---

## Classes, Attributes & Methods

```python
class BankAccount:
    bank_name = "PyBank"            # class attribute (shared across instances)

    def __init__(self, owner: str, balance: float = 0.0) -> None:
        self.owner = owner          # instance attribute
        self._balance = balance     # single underscore = internal convention

    def deposit(self, amount: float) -> None:
        if amount <= 0:
            raise ValueError("Deposit must be positive")
        self._balance += amount

    @property
    def balance(self) -> float:     # read-only property
        return self._balance

    @classmethod
    def from_string(cls, raw: str) -> "BankAccount":
        owner, amount = raw.split(":")
        return cls(owner, float(amount))

    @staticmethod
    def is_valid_amount(amount: float) -> bool:
        return amount > 0

    def __repr__(self) -> str:
        return f"BankAccount(owner={self.owner!r}, balance={self._balance!r})"
```

| Method Type | Decorator | First Arg | Use For |
| --- | --- | --- | --- |
| Instance method | none | `self` | Reads/modifies instance state |
| Class method | `@classmethod` | `cls` | Alternative constructors, class state |
| Static method | `@staticmethod` | none | Utility function grouped on the class |

---

## Encapsulation Conventions

Python relies on convention ("we are all consenting adults here"):
- `name` — public API.
- `_name` — internal / protected by convention.
- `__name` — **name-mangled** to `_ClassName__name` (prevents accidental subclass clashes, not true security).

Use `@property` (and `@x.setter`) to add validation without breaking attribute-access syntax.

---

## Inheritance, `super()` & MRO

```python
class Animal:
    def __init__(self, name: str) -> None:
        self.name = name

    def speak(self) -> str:
        return "..."

class Dog(Animal):
    def __init__(self, name: str, breed: str) -> None:
        super().__init__(name)      # cooperative inheritance
        self.breed = breed

    def speak(self) -> str:
        return "Woof!"
```

- Multiple inheritance uses **C3 Linearization** to compute the **MRO** (Method Resolution Order).
- Inspect it with `MyClass.__mro__` or `MyClass.mro()`.
- **Composition over inheritance:** prefer holding helper objects as attributes unless there is a true "is-a" relationship.

---

## Polymorphism, ABCs & Protocols

### Duck Typing
"If it walks like a duck and quacks like a duck, it's a duck." Any object implementing the needed method works.

### Abstract Base Classes (`abc.ABC`) — Nominal Typing
Enforces that subclasses implement required methods at instantiation time.

```python
from abc import ABC, abstractmethod

class Shape(ABC):
    @abstractmethod
    def area(self) -> float: ...

class Circle(Shape):
    def __init__(self, r: float) -> None:
        self.r = r

    def area(self) -> float:
        return 3.14159 * self.r * self.r
```

### `typing.Protocol` — Structural Typing (Modern Duck Typing)
```python
from typing import Protocol

class Drawable(Protocol):
    def draw(self) -> None: ...

def render(obj: Drawable) -> None:
    obj.draw()      # works for any class with draw(), no inheritance needed!
```

---

## Dataclasses (`@dataclass`, Python 3.7+)

Automatically generates `__init__`, `__repr__`, `__eq__`, and optionally ordering & immutability.

```python
from dataclasses import dataclass, field

@dataclass(frozen=True, slots=True)
class Point:
    x: float
    y: float

@dataclass
class Cart:
    items: list[str] = field(default_factory=list)  # safe mutable default!
```

- `frozen=True` makes instances immutable and hashable (usable as dict keys / set members).
- `slots=True` (3.10+) reduces memory usage and speeds up attribute access.

---

## Dunder (Magic) Methods — The Data Model

Special methods let your objects work natively with Python's built-in syntax and functions.

| Syntax | Method | Purpose |
| --- | --- | --- |
| `repr(obj)` | `__repr__` | Unambiguous developer representation |
| `str(obj)` | `__str__` | Human-readable string (falls back to `__repr__`) |
| `a == b` | `__eq__` | Value equality |
| `hash(obj)` | `__hash__` | Hash value (define alongside `__eq__` if immutable) |
| `a < b` | `__lt__` | Ordering (use `@functools.total_ordering`) |
| `len(obj)` | `__len__` | Container size (also used for truthiness if no `__bool__`) |
| `bool(obj)` | `__bool__` | Truthiness |
| `obj[k]` | `__getitem__` | Indexing / slicing |
| `x in obj` | `__contains__` | Membership test |
| `iter(obj)` | `__iter__` | Iteration |
| `obj()` | `__call__` | Make instance callable like a function |
| `with obj:` | `__enter__` / `__exit__` | Context manager |

```python
class Vector:
    def __init__(self, x: float, y: float) -> None:
        self.x = x
        self.y = y

    def __add__(self, other: "Vector") -> "Vector":
        return Vector(self.x + other.x, self.y + other.y)

    def __repr__(self) -> str:
        return f"Vector({self.x}, {self.y})"
```

---

## `__slots__`

Normally every instance stores attributes in a `__dict__` hash table. Defining `__slots__` replaces that with a fixed layout — saving memory when creating millions of small instances.

```python
class Node:
    __slots__ = ("value", "next")
    def __init__(self, value, next=None):
        self.value = value
        self.next = next
```

---

## Quick Practice

1. Difference between `__repr__` and `__str__`?
2. Why does Python forbid using an instance of a class that overrides `__eq__` as a dict key unless `__hash__` is also defined?
3. Rewrite a plain boilerplate class with `__init__`, `__repr__`, and `__eq__` using `@dataclass`.
