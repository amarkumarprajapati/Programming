# 06 — Iterators, Generators & Functional Tools

> Generators and `itertools` let you process **gigantic or infinite data streams** lazily with minimal memory.

---

## Iterable vs Iterator Protocol

- **Iterable:** any object implementing `__iter__()` (returns an iterator) or `__getitem__()`. Examples: `list`, `tuple`, `str`, `dict`, `set`, `range`.
- **Iterator:** any object implementing **both** `__iter__()` (returns `self`) and `__next__()` (returns next item or raises `StopIteration`).

```python
nums = [10, 20, 30]
it = iter(nums)     # calls nums.__iter__()
next(it)            # 10
next(it)            # 20
next(it)            # 30
# next(it)          # raises StopIteration
```

> Iterators are **single-use**: once exhausted, iterating again yields nothing.

---

## Generators (`yield`)

A function containing `yield` returns a **generator object** (which is automatically an iterator). State is paused and resumed between `next()` calls.

```python
def fibonacci(limit: int):
    a, b = 0, 1
    while a < limit:
        yield a
        a, b = b, a + b

list(fibonacci(20))     # [0, 1, 1, 2, 3, 5, 8, 13]
```

### `yield from` (Delegating to a Sub-generator)
```python
def flatten(nested):
    for item in nested:
        if isinstance(item, list):
            yield from flatten(item)
        else:
            yield item

list(flatten([1, [2, [3, 4]], 5]))   # [1, 2, 3, 4, 5]
```

### Generator Expression vs List Comprehension
```python
# Eager — allocates full list in memory
squares_list = [x * x for x in range(1_000_000)]

# Lazy — computes one value at a time, O(1) memory
squares_gen = (x * x for x in range(1_000_000))
total = sum(squares_gen)
```

---

## `itertools` — Essential Building Blocks

```python
import itertools

# Infinite iterators (always bound with islice or break!)
itertools.count(10, 2)                  # 10, 12, 14, ...
list(itertools.islice(itertools.count(1), 5))   # [1, 2, 3, 4, 5]

# Chaining & chunking
list(itertools.chain([1, 2], [3, 4]))           # [1, 2, 3, 4]
list(itertools.batched([1, 2, 3, 4, 5], 2))     # [(1, 2), (3, 4), (5,)]  (Python 3.12+)

# Combinatorics
list(itertools.permutations([1, 2, 3], 2))      # ordered pairs
list(itertools.combinations([1, 2, 3], 2))      # unordered pairs

# Grouping (data MUST be pre-sorted by the key!)
data = [("a", 1), ("a", 2), ("b", 3)]
for key, group in itertools.groupby(data, key=lambda x: x[0]):
    print(key, list(group))

# Running totals
list(itertools.accumulate([1, 2, 3, 4]))        # [1, 3, 6, 10]
```

---

## `functools` — Functional Utilities

```python
from functools import cache, lru_cache, partial, reduce

# partial — pre-fill arguments
base2 = partial(int, base=2)
base2("1010")                           # 10

# reduce — fold iterable into one value (prefer sum/min/max when possible)
product = reduce(lambda a, b: a * b, [1, 2, 3, 4])  # 24

# cache / lru_cache — automatic memoization
@lru_cache(maxsize=256)
def expensive(x: int) -> int:
    return x * x
```

- `@functools.wraps(fn)` — preserves metadata in decorators.
- `@functools.total_ordering` — derive all rich comparisons from `__eq__` and one of `__lt__`/`__le__`/`__gt__`/`__ge__`.
- `@functools.singledispatch` — type-based function overloading.

---

## Sorting & `key=` Functions

Python uses **Timsort** — stable, O(n log n) worst case, O(n) on nearly sorted data.

```python
users = [("Asha", 30), ("Dev", 25), ("Maya", 25)]
# Sort by age ascending, then name ascending
sorted(users, key=lambda u: (u[1], u[0]))
# [('Dev', 25), ('Maya', 25), ('Asha', 30)]

# Negate numeric key to mix ascending and descending
counts = {"b": 2, "a": 2, "c": 5}
sorted(counts.items(), key=lambda item: (-item[1], item[0]))
```

`map()` and `filter()` exist and are lazy, though list comprehensions / generator expressions are usually preferred for readability.

---

## Quick Practice

1. Write a generator `read_matching(lines, keyword)` that yields only lines containing `keyword` (case-insensitive).
2. Why does `itertools.groupby` require sorted input?
3. What is the difference between returning a `list` and using `yield` when processing a 5 GB log file?
