import re


def count_words(text: str) -> dict[str, int]:
    counts: dict[str, int] = {}
    for word in re.findall(r"[^\W_]+", text.casefold()):
        counts[word] = counts.get(word, 0) + 1
    return counts


if __name__ == "__main__":
    counts = count_words("Learn Python. Practice Python. Learn by doing.")
    for word, count in sorted(counts.items(), key=lambda item: (-item[1], item[0])):
        print(f"{word}: {count}")
