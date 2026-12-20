# Python — Complete Learning Guide

A structured, modern **Python 3.13+** curriculum covering everything from core syntax to internals, concurrency, standard library mastery, and interview preparation.

---

## Learning Path

Read the guides in order, then run the practice scripts and try the exercises at the end of each guide.

| # | Guide | Key Concepts |
| --- | --- | --- |
| 01 | [01-basics-and-data-types.md](01-basics-and-data-types.md) | Execution model, variables, built-in types, operators, `==` vs `is`, truthiness, casting, f-strings, string methods |
| 02 | [02-control-flow-and-data-structures.md](02-control-flow-and-data-structures.md) | `if`/`elif`/`else`, `match`/`case`, loops, `enumerate`/`zip`, `list`/`tuple`/`set`/`dict`, slicing, mutability, shallow vs deep copy, comprehensions, Big-O table |
| 03 | [03-functions-scope-and-closures.md](03-functions-scope-and-closures.md) | Parameters (`/`, `*`, `*args`, `**kwargs`), mutable default gotcha, LEGB scope, `global`/`nonlocal`, lambdas, closures, decorators, recursion, type hints |
| 04 | [04-oop-and-data-model.md](04-oop-and-data-model.md) | Classes, `@property`, `@classmethod`/`@staticmethod`, encapsulation, inheritance & MRO, `ABC`, `Protocol`, `@dataclass`, dunder methods, `__slots__` |
| 05 | [05-errors-files-and-modules.md](05-errors-files-and-modules.md) | Exception hierarchy, `try`/`except`/`else`/`finally`, custom exceptions, context managers (`with`), `pathlib`, JSON/CSV, modules & `venv` |
| 06 | [06-iterators-generators-and-functional.md](06-iterators-generators-and-functional.md) | Iterable vs Iterator, `yield` & `yield from`, generator expressions, `itertools`, `functools`, sorting with `key=` |
| 07 | [07-concurrency-memory-and-internals.md](07-concurrency-memory-and-internals.md) | Reference counting & cyclic GC, interning, the GIL (and 3.13 free-threaded note), `asyncio` (`gather`, `TaskGroup`), `threading`, `multiprocessing`, `concurrent.futures` |
| 08 | [08-stdlib-testing-and-interview.md](08-stdlib-testing-and-interview.md) | Essential stdlib (`collections`, `heapq`, `bisect`, `datetime`, `re`), `unittest`/`pytest`, top 10 gotchas, DSA patterns, code quality checklist |

---

## Runnable Practice Scripts

Run these from the Programming workspace root with Python 3:

```powershell
python language-fundamentals/python/practice_examples.py
python language-fundamentals/python/fundamentals.py
python language-fundamentals/python/dsa.py
```

### `practice_examples.py`
Executable self-checks covering every guide (`01`–`08`): float precision, slicing, `match`/`case`, deep copying, closures, decorators, `@cache`, `@dataclass`, context managers, generators, `itertools.batched`, `asyncio.TaskGroup`, `Counter`, `heapq`, and BFS.

### `fundamentals.py`
Read `fundamentals.py` to see how functions, loops, dictionaries, regex, and sorting work together to count words case-insensitively and sort by frequency (breaking ties alphabetically).

1. Predict the output before running the script.
2. Change the sample to include uppercase words and punctuation.
3. Add a function that accepts a filename and reads it with `pathlib.Path.read_text(encoding="utf-8")`. Handle a missing file with `FileNotFoundError`.

### `dsa.py`
Read `dsa.py` and trace each function by hand.

1. Use the dictionary in `two_sum` to explain which values have been seen. Try duplicates, negatives, and inputs with no pair. Time: O(n) expected, Space: O(n).
2. Trace `binary_search` on a sorted list. Try an empty list, the first and last positions, and a missing value. Time: O(log n), Space: O(1).
3. Compare the `bfs` function in `practice_examples.py` and trace it on a graph with a cycle.
