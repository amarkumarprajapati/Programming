# CI/CD — 03: Deployment Strategies & GitOps

## Deployment Strategies

| Strategy | How It Works | Rollback Speed | Cost |
| --- | --- | --- | --- |
| **Rolling Update** | Replaces Pods/instances gradually | Medium | Low |
| **Blue–Green** | Spins up full Green env, flips LB from Blue | **Instant** | High (2× briefly) |
| **Canary** | Routes 5% → 25% → 100% traffic watching metrics | Fast | Low–Medium |
| **Feature Flags** | Ships code dark; toggles per user/cohort | Instant | Very low |

> For zero-downtime schema changes, use **expand-and-contract migrations**: add nullable column → dual write & backfill → switch reads → drop old column.

## GitOps (ArgoCD / Flux)
- Git is the **single source of truth** for cluster state and manifests.
- An in-cluster agent (**ArgoCD**) pulls desired state from Git and reconciles automatically — CI never needs direct cluster admin credentials!
- Drift is detected immediately, and rollback is just `git revert`.
