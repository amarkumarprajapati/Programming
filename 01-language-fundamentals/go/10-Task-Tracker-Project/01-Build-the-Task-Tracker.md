# Build the task tracker

Build a task tracker whose features follow the chapters. Start with a single module and split packages when their responsibilities become clear.

1. **CLI.** Create, list, and complete tasks in memory. Reject blank titles and invalid IDs. Add table-driven tests.
2. **HTTP.** Build `POST /tasks`, `GET /tasks`, `GET /tasks/{id}`, and `PATCH /tasks/{id}` for completion. Return tasks in ID order and document status codes and response bodies. Verify repeated completion leaves the same stored state.
3. **Persistence.** Create a migration with a generated primary key, required title, completion flag, and creation timestamp. Implement the store with PostgreSQL and confirm tasks survive a restart.
4. **Concurrency.** Add a bounded worker pool that exports completed tasks on demand. Cancel exports when the service shuts down. Test both a full queue and cancellation.
5. **Operations.** Add structured logs, health and readiness endpoints, graceful shutdown, and a CI build. Write down how to run a migration and how to exercise the service locally.

The capstone is complete when automated tests cover the HTTP success and failure paths, concurrent store access passes the race check on a supported platform, and a clean local database can apply the migration and persist tasks across a restart. Measure the list endpoint under a repeatable load and record one observation before changing performance-related code.

Review [system design](../../../06-system-design/01-system-design-checklist.md) and [DevOps](../../../07-devops/devops-aws-kubernetes-cicd-interview.md) as you prepare to deploy.

Next lesson → [Run and deploy the service](02-Run-and-Deploy-the-Service.md)
