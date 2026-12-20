# CI/CD — 01: Fundamentals & Pipeline Stages

## CI vs Continuous Delivery vs Continuous Deployment
- **Continuous Integration (CI):** every PR/push automatically runs lint, type-check, tests, build, and security scans.
- **Continuous Delivery:** artifacts promote through staging automatically; production deploy needs a manual approval click.
- **Continuous Deployment:** every green commit on `main` deploys directly to production automatically.

## Standard Pipeline Flow
```text
Push / PR
  ↓
1. Lint & Format       (ruff / eslint / prettier)
2. Unit & Int Tests    (pytest / jest + test DB)
3. Security Scans      (SAST, dependency audit, secret scan, Trivy image scan)
4. Build & Tag Image   (git SHA tag — never rely only on :latest)
5. Push to Registry    (ECR / GHCR / Docker Hub)
6. Deploy Staging      (smoke tests + health checks)
7. Deploy Production   (rolling / blue-green / canary + auto-rollback)
```

## DORA Metrics
1. **Deployment Frequency** — how often you ship.
2. **Lead Time for Changes** — commit → running in prod.
3. **Change Failure Rate** — % of deploys causing an incident.
4. **MTTR** — time to recover from failure.
