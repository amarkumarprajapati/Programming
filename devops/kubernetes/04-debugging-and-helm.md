# Kubernetes — 04: Debugging & Helm

## Essential `kubectl` Commands
```powershell
kubectl get pods -n prod -o wide
kubectl describe pod <pod> -n prod
kubectl logs -f <pod> -n prod --previous
kubectl exec -it <pod> -n prod -- /bin/sh
kubectl rollout status deploy/api -n prod
kubectl rollout undo deploy/api -n prod
kubectl top pods -n prod
kubectl get events -n prod --sort-by=.lastTimestamp
```

## Common Pod Failure States

| State | Usual Cause | First Check |
| --- | --- | --- |
| `ImagePullBackOff` | Wrong tag, missing registry secret, network | `kubectl describe pod` events |
| `CrashLoopBackOff` | App crashes on boot / missing env var | `kubectl logs --previous` |
| `OOMKilled` (exit 137) | Exceeded memory `limit` | Raise limit or fix memory leak |
| `Pending` | Not enough CPU/RAM, taints, unbound PVC | `kubectl describe pod` scheduler message |

## Helm Basics
Helm is the package manager for Kubernetes — **charts** template YAML manifests per environment using `values-dev.yaml` and `values-prod.yaml`.

```powershell
helm upgrade --install api ./chart -n prod -f values-prod.yaml
helm history api -n prod
helm rollback api 1 -n prod
```
