# Docker — 01: Basics & Architecture

> Containers package your app and its dependencies so it runs identically on your laptop, CI, and production.

## Container vs Virtual Machine

| Feature | Virtual Machine (VM) | Container |
| --- | --- | --- |
| Kernel | Full guest OS + hypervisor | Shares host Linux kernel |
| Size | Gigabytes | Megabytes |
| Startup | Minutes | Milliseconds to seconds |
| Isolation | Hardware-level | Linux **namespaces** (isolation) & **cgroups** (CPU/RAM limits) |

## Core Concepts
- **Image:** immutable, layered read-only template.
- **Container:** running writable instance of an image (ephemeral by default).
- **Registry:** stores images (Docker Hub, AWS ECR, GHCR).
- **Engine / Daemon:** builds, pulls, and runs containers.

## Quick Commands
```powershell
docker pull python:3.13-slim
docker run -d --name web -p 8000:8000 python:3.13-slim
docker ps -a
docker logs -f web
docker stop web
docker rm web
```
