# 07. Running a Go service in production

- **Configuration.** Read the listen address and database connection settings at startup. Set development defaults where appropriate and fail on invalid settings. Pass credentials through your deployment environment and keep them out of logs.
- **Timeouts.** Configure an `http.Server` with header, read, write, and idle timeouts suited to the service's request sizes and latency budget. Set deadlines for outbound HTTP and SQL calls.
- **Graceful shutdown.** Use `signal.NotifyContext` to detect termination, then call `Server.Shutdown` with a fresh timeout context. Wait for shutdown to finish before closing the database. Treat `http.ErrServerClosed` as the expected listener result during shutdown.
- **Observability.** Record structured logs with `log/slog`. Track request rates, error rates, and latency. Use route patterns as metric labels to avoid a separate series for every task ID.
- **Health.** Keep liveness checks cheap. Use a separate readiness endpoint to report whether the service can accept traffic, including a bounded database check if needed.
- **Build and deploy.** Run format, vet, and test checks in CI. Build the executable, apply schema migrations as a deployment step, and confirm readiness before routing traffic. Retain the prior artifact and plan migrations so a rollback can still read the schema.

**Practice.** Start the service, issue requests during shutdown, and check that active requests can finish within the configured deadline. Exercise database downtime and check the readiness response and logs.

[Go HTTP server documentation](https://pkg.go.dev/net/http#Server)
