# Observability — 01: Metrics, Logs, Traces & SRE

## Three Pillars

| Pillar | What It Shows | Common Tools |
| --- | --- | --- |
| **Metrics** | Aggregated numbers over time (RPS, errors, p95/p99) | **Prometheus**, **Grafana**, CloudWatch, Datadog |
| **Logs** | Structured JSON events (request ID, status, stack) | **Loki**, ELK/OpenSearch, CloudWatch Logs |
| **Traces** | End-to-end request span breakdown across services | **OpenTelemetry**, Jaeger, Tempo, X-Ray |

## 4 Golden Signals
1. **Latency** (track p95/p99, not averages).
2. **Traffic** (requests/sec, jobs/sec).
3. **Errors** (5xx rate, failed jobs, timeouts).
4. **Saturation** (CPU, RAM, disk I/O, DB pool, queue depth).

## SLI, SLO, SLA & Error Budget
- **SLI:** measurable indicator (e.g., `% of requests < 300 ms`).
- **SLO:** internal target (e.g., `99.9%` uptime → **43.8 min/month** error budget).
- **SLA:** external contract with penalties.
- **Alerting rule:** page only on **user-facing symptoms** with a linked runbook — avoid noisy CPU-only alerts.
