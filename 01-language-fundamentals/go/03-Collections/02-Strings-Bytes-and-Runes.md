# Strings, bytes, and runes

Strings contain bytes. Indexing a string reads a byte. Ranging over it decodes Unicode code points and returns byte offsets. Use `utf8.RuneCountInString` when a validation rule counts code points.

**Practice.** Print `len("café")` and `utf8.RuneCountInString("café")` after adding `import "unicode/utf8"` to your program's imports. Explain why the results are 5 and 4.

Next lesson → [Structs, pointers, and methods](../04-Structs-and-Interfaces/01-Structs-Pointers-and-Methods.md)
