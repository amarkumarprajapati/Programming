# 07 — Concurrency, Memory & CPython Internals

> Knowing how CPython manages memory, handles the GIL, and chooses between `asyncio`, threads, and processes makes you dangerous in both production engineering and system-design interviews.

---

## Memory Management in CPython

CPython uses **two mechanisms** together:

1. **Reference Counting (primary):**
   Every object stores a reference count. When it drops to `0`, memory is freed immediately.
   ```python
   import sys
   a = []
   sys.getrefcount(a)      # count includes the temporary argument ref
   ```
2. **Cyclic Garbage Collector (`gc` module):**
   Handles reference cycles (e.g., `a.next = b; b.next = a`) that reference counting alone can never free. Runs periodically in generations (0, 1, 2).

### Avoiding Memory Issues
- Stream large files and datasets with **generators** instead of building huge lists.
- Use `__slots__` on classes with millions of small instances.
- Use `weakref` for caches or parent back-references that shouldn't keep objects alive.
- Close files, sockets, and DB connections with `with` (context managers).

---

## Object Interning & Small-Object Caching

- Small integers (`-5` to `256`) are cached singletons in CPython.
- Identifier-like short strings are often interned.
- Never depend on this behavior — always compare values with `==` and singletons (`None`) with `is`.

---

## The GIL (Global Interpreter Lock)

In standard CPython, the **GIL** is a mutex ensuring only **one thread executes Python bytecode at a time** in a single process.

- **Why it exists:** simplifies reference counting and C extension safety.
- **Impact:**
  - **I/O-bound** work (HTTP requests, DB queries, file/network wait) **does benefit** from threads and `asyncio` because the GIL is released during I/O waits.
  - **CPU-bound** work (image processing, heavy math, compression) does **not** scale across cores with standard threads — use `multiprocessing` or native extensions (NumPy, Rust/C).
- **Python 3.13+ note:** Experimental free-threaded (no-GIL) builds exist (`python3.13t`), enabling true multi-threaded CPU parallelism as the ecosystem adapts.

---

## Concurrency Model Comparison

| Workload | Best Tool | Overhead | Scales Across CPU Cores? |
| --- | --- | --- | --- |
| Many concurrent I/O ops (web APIs, scrapers) | `asyncio` | Very low (single thread, event loop) | No |
| Blocking I/O libraries (sync SDKs, files) | `threading` / `ThreadPoolExecutor` | Low | No |
| Heavy CPU computation | `multiprocessing` / `ProcessPoolExecutor` | High (separate processes + IPC) | **Yes** |

---

## `asyncio` — Cooperative Multitasking

Runs many I/O coroutines on a single thread via an **event loop**. Tasks yield control at `await` points.

```python
import asyncio

async def fetch_item(item_id: int) -> str:
    await asyncio.sleep(0.05)       # non-blocking I/O simulation
    return f"item-{item_id}"

async def main() -> list[str]:
    # Concurrent execution with gather
    results = await asyncio.gather(
        fetch_item(1),
        fetch_item(2),
        fetch_item(3),
    )
    return results

# Structured concurrency with TaskGroup (Python 3.11+)
async def main_structured() -> list[str]:
    async with asyncio.TaskGroup() as tg:
        tasks = [tg.create_task(fetch_item(i)) for i in range(1, 4)]
    return [t.result() for t in tasks]

if __name__ == "__main__":
    print(asyncio.run(main()))
```

> **Trap:** calling blocking code like `time.sleep()` or synchronous `requests.get()` inside `async def` freezes the entire event loop. Use `await asyncio.sleep()` or `await asyncio.to_thread(blocking_fn, arg)`.

---

## `concurrent.futures` — Clean High-Level Pools

The easiest API for both threads and processes:

```python
from concurrent.futures import ThreadPoolExecutor, ProcessPoolExecutor

def square(n: int) -> int:
    return n * n

# I/O-bound: ThreadPoolExecutor
with ThreadPoolExecutor(max_workers=4) as pool:
    results = list(pool.map(square, [1, 2, 3, 4]))

# CPU-bound: ProcessPoolExecutor (guard with if __name__ == "__main__":)
# with ProcessPoolExecutor() as pool:
#     results = list(pool.map(square, range(100)))
```

> On Windows, always guard `multiprocessing` / `ProcessPoolExecutor` code inside `if __name__ == "__main__":`.

---

## Bytecode Inspection (`dis`)

You can inspect the exact bytecode CPython executes:

```python
import dis

def add(a, b):
    return a + b

dis.dis(add)
```

---

## Quick Practice

1. You need to download 500 web pages concurrently — `asyncio`, `threading`, or `multiprocessing`? What if you need to hash 500 huge files?
2. Why does `a = []; b = []; a.append(b); b.append(a)` not leak forever in Python even though refcounts never hit zero?
3. What happens if you call `time.sleep(5)` inside an `async def` coroutine?
