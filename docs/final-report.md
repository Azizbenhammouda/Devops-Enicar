# DevOps Project — Final Report

## Architecture

DevOps Enicar is a small Go REST API for project tasks, written in a single file of under 150 lines. The standard-library HTTP server provides create, list, read, update, and delete operations, plus health and Prometheus metrics endpoints; the only external dependency is the official Prometheus client library. Task records are held in a mutex-protected in-memory map, so this demonstration deliberately does not claim persistence across restarts. The service runs as a non-root user in a minimal container and is deployed behind a Kubernetes ClusterIP service.

## Tools and delivery

The project uses Go modules, Git/GitHub, Docker, Docker Compose, GitHub Actions, Kubernetes (kind or minikube), Prometheus, and Grafana. The workflow runs race-enabled Go tests and `go vet`, then performs gosec SAST, OWASP ZAP baseline DAST against a running API, and a Trivy image scan. On pushes to `main`, it deploys the container into an ephemeral kind cluster and checks rollout and health. Pushes to `main` publish the image to Docker Hub (`latest` and the commit SHA) and version tags publish a versioned image, when the repository's Docker Hub credentials are configured. GitHub issue and pull request templates support the required task breakdown and peer-review exchange.

## Observability and security

Every HTTP response includes an `X-Request-ID`; the same trace identifier, HTTP method, path, and duration appear in a structured JSON log. Request errors are logged with their status and message. `/metrics` exposes a request counter and a request-duration histogram, both labelled by method and status code. A provisioned Grafana dashboard shows request rate by status code, p95 and average latency, total requests, and error rate. The Compose stack provides an easy local view of these signals.

The container uses a scratch runtime, a fixed non-root UID, and no writable root filesystem. Kubernetes additionally disables service-account token mounting, drops capabilities, applies a seccomp profile, limits resources, and defines liveness/readiness probes. Automated source, image, and runtime scans run in CI; their reports are retained as workflow evidence. gosec reported no issues. The first OWASP ZAP baseline scan found two Low-risk missing security headers and cacheable responses; the API now sets `X-Content-Type-Options`, `Cross-Origin-Resource-Policy` and `Cache-Control: no-store`, and the re-scan reports no failures. Screenshots and raw reports are in `docs/evidence/`.

## Local operations and lessons

Run `docker compose up --build` to start the API, Prometheus, and Grafana. Use the documented `kubectl` commands to load the image into kind/minikube and access the service through port forwarding. Before presenting, execute the workflow on the GitHub repository, save its actual SARIF/ZAP/Trivy and deployment results, publish a versioned image with configured secrets, and capture the dashboard and request logs. A future production version should replace in-memory storage with a database, add authentication and rate limiting, and export distributed traces to an OpenTelemetry collector.

The project emphasizes small, independently reviewable changes and automated checks. The main operational tradeoff is that the intentionally minimal backend is easy to understand and deploy but is not durable or designed for multiple replicas with shared task state.
