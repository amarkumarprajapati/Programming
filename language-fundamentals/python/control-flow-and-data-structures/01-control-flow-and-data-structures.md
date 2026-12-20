# 02 — Control Flow & Built-in Data Structures

> Choosing the right data structure often matters more than clever algorithms. This guide covers control flow, every core container, slicing, mutability, copying, and comprehensions.

---

## Conditionals

```python
score = 84

if score >= 90:
    grade = "A"
elif score >= 75:
    grade = "B"
else:
    grade = "C"

# Ternary (conditional expression)
status = "pass" if score >= 40 else "fail"
```

---

## Structural Pattern Matching (`match` / `case`, Python 3.10+)

More expressive than `switch` — matches values, shapes, types, and guards.

```python
def handle(event: dict | tuple | str) -> str:
    match event:
        case "ping":
            return "pong"
        case ("move", x, y) if x >= 0 and y >= 0:
            return f"move to ({x}, {y})"
        case {"type": "error", "code": code}:
            return f"error {code}"
        case int() | float() as n:
            return f"number {n}"
        case _:
            return "unknown"
```

---

## Loops & Loop Helpers

```python
# for loop iterates over any iterable
for i in range(0, 10, 2):       # 0, 2, 4, 6, 8
    ...

# enumerate — index + value (avoid manual index counters)
names = ["Asha", "Dev", "Maya"]
for index, name in enumerate(names, start=1):
    print(f"{index}. {name}")

# zip — iterate multiple iterables in parallel
scores = [90, 82, 95]
for name, score in zip(names, scores, strict=True):   # strict=True (3.10+) checks equal length
    print(name, score)

# while loop
n = 3
while n > 0:
    n -= 1
```

### `for ... else` / `while ... else`
The `else` block runs **only if the loop finished normally** (no `break` executed).

```python
target = 7
for x in [2, 4, 6]:
    if x == target:
        print("Found")
        break
else:
    print("Not found")          # runs because break was never hit
```

- `break` exits the innermost loop immediately.
- `continue` skips to the next iteration.
- `pass` is a no-op placeholder.

---

## Core Data Structures at a Glance

| Type | Literal | Ordered? | Mutable? | Duplicates? | Best For |
| --- | --- | --- | --- | --- | --- |
| `list` | `[1, 2, 3]` | Yes | Yes | Yes | General sequences, stacks |
| `tuple` | `(1, 2, 3)` | Yes | No | Yes | Fixed records, dict keys |
| `set` | `{1, 2, 3}` | No | Yes | No | Membership tests, deduping |
| `frozenset` | `frozenset({1, 2})` | No | No | No | Immutable set, dict key |
| `dict` | `{"a": 1}` | Yes (3.7+) | Yes | Unique keys | Key-value lookup, counting |

---

## Lists (`list`)

Dynamic array — O(1) indexed access, amortized O(1) `append()`/`pop()` at the end, O(n) insert/pop at the front.

```python
nums = [1, 2, 3]
nums.append(4)          # [1, 2, 3, 4]
nums.extend([5, 6])     # [1, 2, 3, 4, 5, 6]
nums.insert(0, 0)       # O(n)
last = nums.pop()       # 6, O(1)
nums.remove(3)          # removes first matching value (ValueError if missing)
nums.sort(reverse=True) # in-place Timsort, returns None!
sorted_copy = sorted(nums)  # returns new list, leaves original unchanged
```

> **Tip:** For a FIFO queue or frequent left appends/pops, use `collections.deque` (O(1) both ends) instead of `list.pop(0)` (O(n)).

### Slicing: `seq[start:stop:step]`
`start` is inclusive, `stop` is exclusive.

```python
a = [0, 1, 2, 3, 4, 5]
a[1:4]      # [1, 2, 3]
a[:3]       # [0, 1, 2]
a[3:]       # [3, 4, 5]
a[::2]      # [0, 2, 4]
a[::-1]     # [5, 4, 3, 2, 1, 0] (reversed copy)
a[-2:]      # [4, 5]
```

---

## Tuples (`tuple`)

Immutable, lightweight sequence. Often used for heterogeneous records, multiple return values, and composite dict keys.

```python
point = (10, 20)
single = (42,)          # trailing comma is REQUIRED for a 1-element tuple!
not_a_tuple = (42)      # just the int 42

# Unpacking (including starred unpacking)
x, y = point
first, *middle, last = [1, 2, 3, 4, 5]   # first=1, middle=[2,3,4], last=5
```

> A tuple is shallowly immutable: if it contains a `list`, that inner list can still be mutated (and then the tuple is no longer hashable).

---

## Sets (`set` & `frozenset`)

Hash-based unordered collection of unique **hashable** elements. O(1) average lookup.

```python
a = {1, 2, 3}
b = {3, 4, 5}
empty_set = set()       # NOTE: {} creates an empty dict, NOT a set!

a | b                   # union: {1, 2, 3, 4, 5}
a & b                   # intersection: {3}
a - b                   # difference: {1, 2}
a ^ b                   # symmetric difference: {1, 2, 4, 5}
a.add(10)
a.discard(999)          # safe remove (no error if missing)
```

---

## Dictionaries (`dict`)

Hash table mapping **hashable keys** to arbitrary values. Preserves insertion order (guaranteed since Python 3.7).

```python
user = {"name": "Asha", "role": "dev"}

user["name"]                    # "Asha" (KeyError if missing)
user.get("city", "Unknown")     # "Unknown" (safe default)
user.setdefault("tags", []).append("python")

# Iteration
for key, value in user.items():
    print(key, value)

# Merging (Python 3.9+)
defaults = {"theme": "dark", "lang": "en"}
overrides = {"lang": "hi"}
merged = defaults | overrides   # {'theme': 'dark', 'lang': 'hi'}
defaults |= overrides           # update in place
```

**What is hashable?**
Immutable built-ins (`int`, `float`, `str`, `bytes`, `tuple` of hashables, `frozenset`, `bool`, `None`).
Lists, dicts, and sets are **not** hashable and cannot be dict keys or set elements.

---

## Mutability, References & Copying

```python
# Assignment copies the REFERENCE, not the object
a = [1, 2, 3]
b = a
b.append(4)
print(a)                # [1, 2, 3, 4] — same object!

# Shallow copy — new outer container, shared nested objects
import copy
nested = [[1, 2], [3, 4]]
shallow = nested.copy()             # or list(nested) or nested[:]
shallow[0].append(99)
print(nested[0])                    # [1, 2, 99] — mutated!

# Deep copy — recursively copies nested objects
deep = copy.deepcopy(nested)
deep[0].append(100)
print(nested[0])                    # [1, 2, 99] — untouched
```

---

## Comprehensions

Concise, readable way to build collections. Avoid nesting more than two levels.

```python
# List comprehension
squares = [x * x for x in range(6) if x % 2 == 0]       # [0, 4, 16]

# Dict comprehension
word_len = {w: len(w) for w in ["hi", "python"]}        # {'hi': 2, 'python': 6}

# Set comprehension
unique_chars = {ch.lower() for ch in "Hello"}           # {'h', 'e', 'l', 'o'}

# Flatten 2D list
matrix = [[1, 2], [3, 4]]
flat = [n for row in matrix for n in row]               # [1, 2, 3, 4]

# Generator expression (lazy — computes on demand, O(1) memory)
total = sum(x * x for x in range(1_000_000))
```

---

## Time Complexity Cheat Sheet (Average Case)

| Operation | `list` | `dict` | `set` | `deque` |
| --- | --- | --- | --- | --- |
| Access by index/key | O(1) | O(1) | — | O(n) |
| Membership (`x in c`) | O(n) | O(1) (keys) | O(1) | O(n) |
| Append / Add right | O(1) | O(1) | O(1) | O(1) |
| Append / Pop left | O(n) | — | — | O(1) |
| Delete | O(n) | O(1) | O(1) | O(n) |
| Sort | O(n log n) | — | — | — |

---

## Quick Practice

1. Given `nums = [1, 2, 3, 2, 4, 1]`, deduplicate while **preserving order** (hint: `list(dict.fromkeys(nums))`).
2. Why does `grid = [[0] * 3] * 3` create a subtle bug when you set `grid[0][0] = 1`? Fix it with a list comprehension.
3. Rewrite a `for` loop that filters even numbers and squares them as a list comprehension.
