# Modules and package layout

A module defines the import path prefix and records dependencies in `go.mod`. Each package normally lives in a single directory. Export only the functions and types a caller needs. When your program grows, put its entry point in `cmd/tasktracker` and project-specific packages in `internal`.

A name that starts with an uppercase letter, such as `Task`, can be used from another package. A lowercase name, such as `pending`, stays local to its package.

**Practice.** List the declarations in your task tracker and identify which names another package would need. Keep the exercises in `package main` while you work through the fundamentals.

Next lesson → [Generics](02-Generics.md)
