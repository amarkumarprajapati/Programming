def two_sum(values: list[int], target: int) -> tuple[int, int] | None:
    """Return the indices of two distinct entries that add up to target."""
    seen: dict[int, int] = {}
    for index, value in enumerate(values):
        complement = target - value
        if complement in seen:
            return seen[complement], index
        seen[value] = index
    return None


def binary_search(values: list[int], target: int) -> int | None:
    """Return the index of target in an ascending list, if it exists."""
    low = 0
    high = len(values) - 1
    while low <= high:
        middle = (low + high) // 2
        if values[middle] == target:
            return middle
        if values[middle] < target:
            low = middle + 1
        else:
            high = middle - 1
    return None


if __name__ == "__main__":
    print(two_sum([2, 7, 11, 15], 9))
    print(binary_search([1, 3, 5, 7, 9], 7))
