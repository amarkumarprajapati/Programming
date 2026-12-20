# 08 — Standard Library, Testing & Interview Prep

> Python ships "batteries included." Mastering the standard library, testing habits, and classic gotchas will make you fast and confident in real projects and coding interviews.

---

## Must-Know Standard Library Modules

| Module | Key Tools | Common Use |
| --- | --- | --- |
| `collections` | `Counter`, `defaultdict`, `deque`, `namedtuple` | Frequency counts, grouping, O(1) queues, BFS |
| `heapq` | `heappush`, `heappop`, `nlargest`, `nsmallest` | Min-heap / priority queue (negate values for max-heap) |
| `bisect` | `bisect_left`, `bisect_right`, `insort` | Binary search on sorted lists |
| `itertools` | `chain`, `islice`, `batched`, `accumulate`, `product` | Lazy stream composition & combinatorics |
| `functools` | `cache`, `lru_cache`, `wraps`, `partial` | Memoization & decorators |
| `pathlib` | `Path` | Cross-platform file & path handling |
| `datetime` | `datetime`, `date`, `timedelta`, `timezone` | Always store UTC-aware timestamps |
| `re` | `search`, `findall`, `sub`, `compile` | Regular expressions |
| `dataclasses` | `@dataclass`, `field` | Clean data containers |
| `enum` | `Enum`, `StrEnum`, `IntEnum` | Fixed sets of named constants |
| `logging` | `getLogger`, `basicConfig` | Structured logs (prefer over `print` in apps) |
| `json` / `csv` | `loads`/`dumps`, `DictReader`/`DictWriter` | Serialization & tabular files |
| `urllib` / `http` | `urllib.parse`, `http.client` | URL parsing (use `httpx`/`requests` for apps) |

### Quick `collections` & `heapq` Snippets
```python
from collections import Counter, defaultdict, deque
import heapq

# Counter
counts = Counter("mississippi")
counts.most_common(2)           # [('i', 4), ('s', 4)]

# defaultdict — grouping without key checks
groups: dict[str, list[str]] = defaultdict(list)
for word in ["bat", "ant", "ball"]:
    groups[word[0]].append(word)

# deque — O(1) queue for BFS
queue = deque(["start"])
queue.append("next")
current = queue.popleft()

# heapq — min-heap
heap = [5, 1, 3]
heapq.heapify(heap)
heapq.heappush(heap, 2)
smallest = heapq.heappop(heap)  # 1
```

---

## Testing (`unittest` & `pytest`)

Python includes `unittest` in the stdlib; **`pytest`** is the industry standard for readable tests.

```python
# Standard library unittest
import unittest

def is_palindrome(text: str) -> bool:
    cleaned = "".join(ch.casefold() for ch in text if ch.isalnum())
    return cleaned == cleaned[::-1]

class TestPalindrome(unittest.TestCase):
    def test_valid(self) -> None:
        self.assertTrue(is_palindrome("Race car!"))

    def test_invalid(self) -> None:
        self.assertFalse(is_palindrome("python"))
```

With `pytest`, tests are plain functions with `assert`:
```python
def test_valid():
    assert is_palindrome("Race car!")
```
Run with `python -m unittest` or `pytest`.

---

## Classic Python Gotchas (Top Interview Traps)

1. **Mutable default arguments:** `def f(x, lst=[]):` shares the same list across calls. Use `lst=None`.
2. **Shallow list multiplication:** `[[0] * 3] * 3` duplicates the *same* inner list reference. Use `[[0] * 3 for _ in range(3)]`.
3. **Late-binding closures:** `[lambda: i for i in range(3)]` returns `[2, 2, 2]`. Fix with `lambda i=i: i`.
4. **Modifying a list while iterating over it:** skips elements. Iterate over a copy (`items[:]`) or build a new list with a comprehension.
5. **Using `is` instead of `==`:** `is` checks identity, not equality. Reserve `is` for `None` / singletons.
6. **Forgetting the trailing comma for a 1-tuple:** `(42)` is an `int`, `(42,)` is a `tuple`.
7. **Empty `{}` is a `dict`, not a `set`:** use `set()` for an empty set.
8. **`list.sort()` returns `None`:** mutates in place. Use `sorted(lst)` when you need a new list.
9. **Floor division with negatives:** `-7 // 2 == -4` (floors toward negative infinity, not toward zero).
10. **Float precision:** `0.1 + 0.2 != 0.3`. Use `math.isclose()` or `decimal.Decimal`.

---

## Core DSA Patterns in Python

| Pattern | Tool / Idiom | Time |
| --- | --- | --- |
| Frequency / Complement lookup | `dict` / `Counter` | O(n) |
| Unique / Seen tracking | `set` | O(n) |
| Two pointers / Sliding window | `left`, `right` indices | O(n) |
| Stack (DFS, matching parens) | `list` (`append` / `pop`) | O(1) push/pop |
| Queue (BFS, shortest unweighted path) | `collections.deque` (`append` / `popleft`) | O(1) push/pop |
| Top-K / Priority queue | `heapq` | O(n log k) |
| Binary search | Manual `low/high` or `bisect` | O(log n) |
| DP / Memoization | `@functools.cache` or DP table | Problem-dependent |

---

## Code Quality Checklist

- Format consistently (PEP 8 — tools: `ruff format` / `black`).
- Lint and catch bugs early (`ruff check`).
- Add type hints for public functions (`mypy` / `pyright`).
- Write clear docstrings and small, single-purpose functions.
- Handle edge cases: empty input, `None`, duplicates, negatives, missing keys/files.
