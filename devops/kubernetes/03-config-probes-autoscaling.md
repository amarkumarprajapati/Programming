# Kubernetes — 03: ConfigMaps, Secrets, Probes & Autoscaling

## Configuration & Secrets
- **ConfigMap:** non-sensitive key-value config or mounted files.
- **Secret:** base64-encoded (NOT encrypted by default!) — enable etcd encryption or use **External Secrets Operator** with AWS Secrets Manager / Vault.
- **PVC / PV:** persistent storage claim bound to a storage volume.

## Resource Requests, Limits & Probes
```yaml
resources:
  requests: { cpu: "100m", memory: "128Mi" }   # scheduler placement & HPA baseline
  limits:   { cpu: "500m", memory: "512Mi" }   # hard ceiling (OOMKilled if RAM exceeded)

startupProbe:
  httpGet: { path: /health, port: 8000 }
  failureThreshold: 30
  periodSeconds: 2
readinessProbe:
  httpGet: { path: /ready, port: 8000 }
  periodSeconds: 10
livenessProbe:
  httpGet: { path: /health, port: 8000 }
  periodSeconds: 20
```

- **Startup probe:** waits for slow boot before running liveness/readiness.
- **Readiness probe:** removes unhealthy Pod from Service traffic.
- **Liveness probe:** restarts a stuck/deadlocked container.

## Autoscaling & RBAC
- **HPA:** scales Pod replicas on CPU/memory/custom metrics (requires `requests`).
- **Cluster Autoscaler / Karpenter:** adds/removes worker nodes when Pods are `Pending`.
- **RBAC:** least-privilege permissions (`ServiceAccount` → `Role`/`ClusterRole` → `RoleBinding`).
