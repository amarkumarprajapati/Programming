# 01 — Basics & Data Types

> Python is a **high-level, dynamically typed, strongly typed, interpreted** language designed for readability and developer productivity.

---

## How Python Runs

```text
source.py
   ↓
Compiler (compiles to bytecode)
   ↓
.pyc bytecode (cached in __pycache__)
   ↓
Python Virtual Machine (PVM — executes bytecode line by line)
```

- **Dynamically typed:** variable types are resolved at runtime; you can rebind a name to a value of any type.
- **Strongly typed:** Python does **not** silently coerce incompatible types (`"1" + 2` raises `TypeError`).
- **Indentation defines blocks:** standard convention (PEP 8) is **4 spaces** per level. Never mix tabs and spaces.

---

## Variables & Naming (PEP 8)

Variables are **labels (references)** pointing to objects in memory — not boxes storing raw values.

```python
user_name = "Asha"          # snake_case for variables and functions
MAX_RETRIES = 3             # UPPER_SNAKE_CASE for constants (by convention)
_internal_value = 42        # leading underscore = internal use

# Multiple assignment & unpacking
x, y = 10, 20
a = b = c = 0               # all point to the same immutable int object
x, y = y, x                 # idiomatic swap — no temp variable needed
```

---

## Built-in Primitive & Core Types

| Type | Example | Mutable? | Notes |
| --- | --- | --- | --- |
| `int` | `42`, `-7`, `1_000_000` | No | Arbitrary precision (no integer overflow) |
| `float` | `3.14`, `1e-5` | No | IEEE 754 64-bit (`0.1 + 0.2 != 0.3`) |
| `complex` | `3 + 4j` | No | Built-in complex numbers |
| `bool` | `True`, `False` | No | Subclass of `int` (`True == 1`, `False == 0`) |
| `str` | `"hello"`, `'hi'` | No | Unicode text sequence |
| `bytes` | `b"hello"` | No | Raw byte sequence (network, binary files) |
| `NoneType` | `None` | No | Represents absence of a value (singleton) |

```python
type(42)                    # <class 'int'>
isinstance(True, int)       # True (bool inherits from int)
isinstance(42, (int, float))# True

# Floating-point precision tip
from decimal import Decimal
Decimal("0.1") + Decimal("0.2")  # Decimal('0.3')

import math
math.isclose(0.1 + 0.2, 0.3)     # True
```

---

## Operators

### Arithmetic
```python
7 + 2    # 9
7 - 2    # 5
7 * 2    # 14
7 / 2    # 3.5   (true division — always returns float)
7 // 2   # 3     (floor division — rounds toward -infinity: -7 // 2 == -4)
7 % 2    # 1     (modulo)
7 ** 2   # 49    (exponentiation)
divmod(7, 2)  # (3, 1) -> (quotient, remainder)
```

### Comparison & Chaining
```python
1 < 5 < 10          # True (same as 1 < 5 and 5 < 10, evaluated once)
1 == 1.0            # True (value equality)
"abc" < "abd"       # True (lexicographical / Unicode code-point order)
```

### Logical & Short-Circuiting
```python
and   # returns first falsy operand, or the last operand
or    # returns first truthy operand, or the last operand
not   # returns bool (True / False)

name = ""
display = name or "Guest"   # "Guest"
```

### Bitwise
```python
5 & 3   # 1 (AND)
5 | 3   # 7 (OR)
5 ^ 3   # 6 (XOR)
~5      # -6 (NOT)
5 << 1  # 10 (left shift)
5 >> 1  # 2  (right shift)
```

### Assignment & Walrus Operator (`:=`)
```python
count += 1

# Walrus operator (assigns inside an expression, Python 3.8+)
if (n := len([1, 2, 3])) > 2:
    print(f"List is too long ({n} elements)")
```

---

## `==` vs `is` (Equality vs Identity)

- `==` compares **values** (calls `__eq__`).
- `is` compares **object identity / memory address** (`id(a) == id(b)`).

```python
a = [1, 2]
b = [1, 2]
a == b      # True  (same contents)
a is b      # False (two distinct list objects)

# Always use `is` for singletons like None
if result is None:
    print("No result")
```

> **Gotcha:** CPython caches small integers (`-5` to `256`) and interns some short strings, so `256 is 256` may be `True` while `1000 is 1000` can be `False`. Never use `is` to compare numbers or strings.

---

## Truthiness (Falsy vs Truthy)

Every object has a boolean value when used in `if`, `while`, or `bool(x)`.

**Falsy values:**
- `None`
- `False`
- Zero numbers: `0`, `0.0`, `0j`
- Empty collections/strings: `""`, `b""`, `[]`, `()`, `{}`, `set()`, `range(0)`
- Custom objects where `__bool__()` returns `False` or `__len__()` returns `0`

Everything else is **truthy** (including `"0"`, `"False"`, `[0]`, `[None]`).

```python
items = []
if not items:               # Pythonic — preferred over `if len(items) == 0:`
    print("Empty")
```

---

## Type Conversion (Casting)

```python
int("42")           # 42
int("ff", 16)       # 255 (base 16)
float("3.14")       # 3.14
str(42)             # "42"
bool(0)             # False
list("abc")         # ['a', 'b', 'c']
tuple([1, 2])       # (1, 2)
set([1, 1, 2])      # {1, 2}
dict([("a", 1)])    # {'a': 1}
```

---

## Strings & Formatting

Strings are **immutable** Unicode sequences.

### f-strings (Preferred — Python 3.6+)
```python
name = "Asha"
score = 93.456
pi = 3.14159

f"Hello, {name}!"               # "Hello, Asha!"
f"Score: {score:.1f}%"          # "Score: 93.5%"
f"{42:05d}"                     # "00042" (zero-padded)
f"{1_000_000:,}"                # "1,000,000"
f"{name = }"                    # "name = 'Asha'" (debug formatting, 3.8+)
f"{'left':<10}|{'right':>10}"   # alignment
```

### Common String Methods
```python
s = "  Hello, Python!  "
s.strip()                   # "Hello, Python!"
s.lower()                   # "  hello, python!  "
s.casefold()                # aggressive lowercase (best for case-insensitive compare)
s.upper()                   # "  HELLO, PYTHON!  "
s.replace("Python", "World")
s.split(",")                # ["  Hello", " Python!  "]
", ".join(["a", "b", "c"])  # "a, b, c"  (O(n) — prefer over + in loops)
"py".startswith("p")        # True
"file.py".removesuffix(".py")  # "file" (Python 3.9+)
"file.py".removeprefix("f")    # "ile.py"
"123".isdigit()             # True
"abc".isalpha()             # True
s.find("Python")            # index or -1
```

### Raw & Multiline Strings
```python
path = r"C:\new\test"       # raw string — backslashes not escaped (great for regex)
doc = """Line 1
Line 2"""
```

---

## Basic I/O

```python
# Output
print("a", "b", "c", sep=" - ", end="\n")

# Input (always returns a str)
# raw = input("Enter age: ")
# age = int(raw)
```

---

## Quick Practice

1. Why is `0.1 + 0.2 == 0.3` `False` in Python, and how do you compare floats safely?
2. What is the difference between `x == None` and `x is None`?
3. Convert `"  Python, 3.13!  "` into `"python 3.13"` using chained string methods.
4. Explain what `"" or "fallback"` evaluates to, and why `0 or 5` evaluates to `5`.
