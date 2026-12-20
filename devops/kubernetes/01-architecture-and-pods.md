# Kubernetes — 01: Architecture & Pods

> Kubernetes reconciles **desired state** (YAML) with **actual state** continuously using control loops.

## Architecture

```text
Control Plane                              Worker Node
├── kube-apiserver  (API entry point)      ├── kubelet      (manages Pods)
├── etcd            (cluster state DB)     ├── kube-proxy   (Service routing)
├── kube-scheduler  (places Pods)          └── containerd   (runs containers)
└── controller-mgr  (reconciles state)
```

## Core Concepts
- **Cluster:** set of control plane + worker nodes.
- **Namespace:** logical isolation (`dev`, `staging`, `prod`).
- **Pod:** smallest deployable unit — 1+ tightly coupled containers sharing IP, localhost, and volumes.
- **Labels & Selectors:** key-value tags (`app: api`) that connect Services/Deployments to Pods.

> Pods are ephemeral — never create standalone Pods in production; manage them with a **Deployment** or **StatefulSet**.
