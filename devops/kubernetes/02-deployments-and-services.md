# Kubernetes — 02: Workloads, Services & Ingress

## Choosing the Right Workload

| Workload | Use Case |
| --- | --- |
| **Deployment** | Stateless web apps / APIs (rolling updates, rollbacks via ReplicaSets) |
| **StatefulSet** | Databases, Kafka (stable DNS names + dedicated persistent volumes) |
| **DaemonSet** | One Pod per node (log shippers, monitoring agents) |
| **Job / CronJob** | Batch or scheduled run-to-completion tasks |

## Deployment + Service YAML
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: prod
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 0
      maxSurge: 1
  selector:
    matchLabels:
      app: api
  template:
    metadata:
      labels:
        app: api
    spec:
      containers:
        - name: api
          image: ghcr.io/org/api:1.2.0
          ports:
            - containerPort: 8000
---
apiVersion: v1
kind: Service
metadata:
  name: api-svc
  namespace: prod
spec:
  type: ClusterIP
  selector:
    app: api
  ports:
    - port: 80
      targetPort: 8000
```

## Service Types & Ingress
- **`ClusterIP`:** internal cluster DNS only (default).
- **`NodePort`:** exposes a static port on every node.
- **`LoadBalancer`:** provisions a cloud L4/L7 LB (AWS NLB/ALB).
- **`Ingress`:** HTTP/HTTPS host & path routing with TLS termination.
