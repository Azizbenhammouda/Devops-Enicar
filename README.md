# DevOps Enicar Task API

A small Go REST API for managing project tasks. It is designed as a hands-on DevOps project: test it, scan it, containerize it, observe it with Prometheus/Grafana, and deploy it to Kubernetes.

## Requirements

- Go 1.26 or newer
- Docker with the Compose plugin
- For Kubernetes: `kubectl` and either kind or minikube

## Run locally

```powershell
go run ./cmd/server
```

The API listens on `http://localhost:8080` by default. Set `PORT` to change it.

### API

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/healthz` | Liveness/readiness check |
| `GET` | `/tasks` | List tasks |
| `POST` | `/tasks` | Create a task |
| `GET` | `/tasks/{id}` | Get a task |
| `PATCH` | `/tasks/{id}` | Update a task's `title` / `done` |
| `DELETE` | `/tasks/{id}` | Delete a task |
| `GET` | `/metrics` | Prometheus metrics |

Example (PowerShell):

```powershell
$task = Invoke-RestMethod -Method Post -Uri http://localhost:8080/tasks `
  -ContentType "application/json" -Body '{"title":"Write the project report"}'
Invoke-RestMethod -Method Patch -Uri "http://localhost:8080/tasks/$($task.id)" `
  -ContentType "application/json" -Body '{"title":"Write the project report","done":true}'
Invoke-RestMethod http://localhost:8080/tasks
Invoke-RestMethod -Method Delete -Uri "http://localhost:8080/tasks/$($task.id)"
Invoke-RestMethod http://localhost:8080/metrics
```

Same thing with curl:

```bash
curl -X POST localhost:8080/tasks -d '{"title":"Write the project report"}'
curl -X PATCH localhost:8080/tasks/1 -d '{"title":"Write the project report","done":true}'
curl localhost:8080/tasks
curl -X DELETE localhost:8080/tasks/1
```

Errors are returned as JSON, e.g. `{"error":"task not found"}`. Task data is held in memory and is lost when the process restarts; this keeps the backend intentionally small (one file, under 150 lines, only dependency: the official Prometheus client).

## Tests

```powershell
go test ./...
go vet ./...
```

The GitHub workflow also runs `go test -race`; local race testing requires CGO and a C compiler.

## Docker and observability

Build and run the complete local stack:

```powershell
$env:GRAFANA_PASSWORD = "choose-a-local-password"
docker compose up --build
```

- API: http://localhost:8080
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3001 (user `admin`, password from `GRAFANA_PASSWORD`)

### Observability

- **Metrics** – `/metrics` exposes `http_requests_total` (counter) and `http_request_duration_seconds` (histogram), both labelled by `method` and `code`. Prometheus scrapes it every 15 s; the provisioned Grafana dashboard *DevOps Enicar API* shows requests/s by status code, p95 and average response time, total requests and error rate.
- **Logs** – every request produces one JSON log line on stdout; errors produce an extra `WARN` line with status and message.
- **Tracing** – each request gets a trace ID. If the caller sends `X-Request-ID` it is reused, otherwise one is generated. It is returned in the `X-Request-ID` response header and appears as `trace_id` in every log line of that request.

Sample log output:

```json
{"level":"WARN","msg":"request failed","trace_id":"XF632PFLO3QRDXKEJU6BT6QFNN","status":404,"error":"task not found"}
{"level":"INFO","msg":"request","trace_id":"XF632PFLO3QRDXKEJU6BT6QFNN","method":"GET","path":"/tasks/9","duration_ms":0}
```

Generate some traffic to see the dashboard move:

```powershell
1..50 | % { Invoke-RestMethod http://localhost:8080/tasks | Out-Null }
```

## Security checks

The GitHub Actions workflow runs gosec (SAST), Trivy against the built image, and OWASP ZAP baseline against a running API (DAST). It keeps the SARIF source scan and ZAP HTML report as CI evidence. The container runs as a non-root user; the Compose and Kubernetes configurations drop Linux capabilities and disable privilege escalation.

## Kubernetes

For kind, build and load the local image before applying the manifests:

```powershell
docker build -t devops-enicar:local .
kind load docker-image devops-enicar:local
kubectl apply -f k8s/
kubectl rollout status deployment/devops-api
kubectl port-forward service/devops-api 8080:8080
```

For minikube, use `minikube image load devops-enicar:local` instead of `kind load`. The API is then available at http://localhost:8080. The GitHub Actions workflow builds and smoke-tests a kind deployment on pushes to `main`.

## CI/CD and GitHub workflow

Pull requests run tests, go vet, SAST, DAST, and an image vulnerability scan. Pushes to `main` additionally publish the image to Docker Hub (`latest` and the commit SHA) and deploy it to an ephemeral kind cluster with a smoke test. Pushing a `v*` tag publishes a versioned image. Publishing needs the repository secrets `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN` (a Docker Hub access token); without them the publish steps are skipped.

The DAST job uploads an artifact `dast-and-observability-evidence` containing the ZAP report, the server's JSON logs, and a metrics snapshot. gosec findings appear under the repository's **Security → Code scanning** tab. The workflow expects the default branch to be named `main`.

Create separate GitHub issues for the API, tests, observability, containerization, security checks, and Kubernetes/CI work. Use a dedicated pull request per issue and ask a classmate to review it; provide at least one constructive peer review yourself. Templates are in `.github/`.

## Deliverables

- Architecture and implementation notes: [docs/final-report.md](docs/final-report.md)
- Evidence (screenshots, scan reports, logs, metrics, Kubernetes): [docs/evidence/](docs/evidence/README.md)
- Ten-minute talk plan: [docs/presentation-outline.md](docs/presentation-outline.md)
- Dockerfile, Compose stack, Kubernetes manifests, and CI/CD workflow are in the repository.
