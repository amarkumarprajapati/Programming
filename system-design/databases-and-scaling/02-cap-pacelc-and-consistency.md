# Databases — 02: CAP, PACELC & Consistency Models

## CAP Theorem
During a network **P**artition, a distributed store must choose between:
- **C — Consistency (Linearizability):** every read sees the latest write or errors. (Example: payments/banking)
- **A — Availability:** every non-failing node responds, possibly with stale data. (Example: social feeds, likes)

## PACELC
Extends CAP to normal operation:
- If **P**artition → **A**vailability vs **C**onsistency
- **E**lse (no partition) → **L**atency vs **C**onsistency

## Consistency Spectrum
- **Strong / Linearizable:** single-copy illusion (higher latency, sync replication).
- **Read-Your-Writes:** a user always sees their own update immediately (route their reads to primary briefly).
- **Eventual:** replicas converge over time when writes stop (lowest latency, highest availability).
