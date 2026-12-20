"""Runnable demonstrations for guides 01 through 08.

Run from the workspace root:
    python language-fundamentals/python/practice_examples.py
"""

from __future__ import annotations

import asyncio
import copy
import functools
import heapq
import itertools
import json
import math
from collections import Counter, defaultdict, deque
from collections.abc import Iterable, Iterator
from contextlib import contextmanager
from dataclasses import dataclass, field


# --- 01 Basics & Data Types -------------------------------------------------
def demo_basics() -> None:
    assert math.isclose(0.1 + 0.2, 0.3)
    assert -7 // 2 == -4
    assert ("" or "guest") == "guest"
    assert [1, 2] == [1, 2] and [1, 2] is not [1, 2]


# --- 02 Control Flow, Data Structures & Copying -----------------------------
def demo_data_structures() -> None:
    # Order-preserving dedupe
    nums = [1, 2, 3, 2, 4, 1]
    assert list(dict.fromkeys(nums)) == [1, 2, 3, 4]

    # Slicing & comprehension
    squares = [x * x for x in range(6) if x % 2 == 0]
    assert squares == [0, 4, 16]
    assert nums[::-1] == [1, 4, 2, 3, 2, 1]

    # Structural pattern matching
    event = {"type": "error", "code": 404}
    match event:
        case {"type": "error", "code": code}:
            status = f"error:{code}"
        case _:
            status = "ok"
    assert status == "error:404"

    # Shallow vs deep copy
    nested = [[1, 2], [3, 4]]
    deep = copy.deepcopy(nested)
    deep[0].append(99)
    assert nested[0] == [1, 2]


# --- 03 Functions, Closures & Decorators ------------------------------------
def make_multiplier(factor: int):
    def multiply(value: int) -> int:
        return value * factor

    return multiply


def call_counter(func):
    @functools.wraps(func)
    def wrapper(*args, **kwargs):
        wrapper.calls += 1
        return func(*args, **kwargs)

    wrapper.calls = 0
    return wrapper


@call_counter
def greet(name: str) -> str:
    return f"Hello, {name}!"


@functools.cache
def fib(n: int) -> int:
    return n if n < 2 else fib(n - 1) + fib(n - 2)


def demo_functions() -> None:
    double = make_multiplier(2)
    assert double(7) == 14

    assert greet("Asha") == "Hello, Asha!"
    assert greet("Dev") == "Hello, Dev!"
    assert greet.calls == 2
    assert greet.__name__ == "greet"

    # Fixed late-binding closure
    fns = [lambda i=i: i for i in range(3)]
    assert [f() for f in fns] == [0, 1, 2]

    assert fib(20) == 6765


# --- 04 OOP & Data Model ----------------------------------------------------
@dataclass(frozen=True, slots=True)
class Point:
    x: float
    y: float

    def __add__(self, other: Point) -> Point:
        return Point(self.x + other.x, self.y + other.y)


@dataclass
class Cart:
    items: list[str] = field(default_factory=list)


def demo_oop() -> None:
    p1 = Point(1, 2)
    p2 = Point(3, 4)
    assert p1 + p2 == Point(4, 6)
    assert hash(p1) == hash(Point(1, 2))  # hashable because frozen=True

    c1, c2 = Cart(), Cart()
    c1.items.append("book")
    assert c2.items == []  # distinct default lists


# --- 05 Exceptions & Context Managers ---------------------------------------
@contextmanager
def tracked_resource(log: list[str]) -> Iterator[str]:
    log.append("open")
    try:
        yield "resource"
    finally:
        log.append("close")


def demo_errors_and_context() -> None:
    log: list[str] = []
    with tracked_resource(log) as res:
        assert res == "resource"
        log.append("use")
    assert log == ["open", "use", "close"]

    payload = json.loads(json.dumps({"ok": True, "count": 3}))
    assert payload == {"ok": True, "count": 3}


# --- 06 Generators & itertools ----------------------------------------------
def flatten(nested: Iterable) -> Iterator:
    for item in nested:
        if isinstance(item, list):
            yield from flatten(item)
        else:
            yield item


def demo_iterators() -> None:
    assert list(flatten([1, [2, [3, 4]], 5])) == [1, 2, 3, 4, 5]
    assert list(itertools.batched([1, 2, 3, 4, 5], 2)) == [(1, 2), (3, 4), (5,)]
    assert list(itertools.accumulate([1, 2, 3, 4])) == [1, 3, 6, 10]


# --- 07 Asyncio Concurrency -------------------------------------------------
async def fetch_value(n: int) -> int:
    await asyncio.sleep(0.01)
    return n * 10


def demo_asyncio() -> None:
    async def run() -> list[int]:
        async with asyncio.TaskGroup() as tg:
            tasks = [tg.create_task(fetch_value(i)) for i in (1, 2, 3)]
        return [t.result() for t in tasks]

    assert asyncio.run(run()) == [10, 20, 30]


# --- 08 Standard Library & BFS ----------------------------------------------
def bfs(graph: dict[str, list[str]], start: str) -> list[str]:
    visited = {start}
    queue = deque([start])
    order: list[str] = []
    while queue:
        node = queue.popleft()
        order.append(node)
        for neighbor in graph.get(node, []):
            if neighbor not in visited:
                visited.add(neighbor)
                queue.append(neighbor)
    return order


def demo_stdlib_and_dsa() -> None:
    counts = Counter("banana")
    assert counts.most_common(1) == [("a", 3)]

    grouped: dict[str, list[str]] = defaultdict(list)
    for word in ["bat", "ant", "ball"]:
        grouped[word[0]].append(word)
    assert grouped["b"] == ["bat", "ball"]

    heap = [5, 1, 3]
    heapq.heapify(heap)
    assert heapq.heappop(heap) == 1

    graph = {"A": ["B", "C"], "B": ["A", "D"], "C": ["D"], "D": []}
    assert bfs(graph, "A") == ["A", "B", "C", "D"]


def main() -> None:
    demos = [
        demo_basics,
        demo_data_structures,
        demo_functions,
        demo_oop,
        demo_errors_and_context,
        demo_iterators,
        demo_asyncio,
        demo_stdlib_and_dsa,
    ]
    for demo in demos:
        demo()
        print(f"PASS: {demo.__name__}")
    print("\nAll Python concept checks passed!")


if __name__ == "__main__":
    main()
