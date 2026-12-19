# Evidence

All evidence was produced locally on 2026-12-19 from this repository. CI produces the same scans on every run (see the workflow's *Security → Code scanning* results and the `dast-and-observability-evidence` artifact).

| # | What | Screenshot | Raw output |
|---|---|---|---|
| 1 | Grafana dashboard (requests/s by status, p95 & average latency, totals, error rate) | [01](screenshots/01-grafana-dashboard.png) | — |
| 2 | Prometheus query `sum by (code) (rate(http_requests_total[1m]))` | [02](screenshots/02-prometheus-query.png) | — |
| 3 | Prometheus scrape target is up | [03](screenshots/03-prometheus-targets.png) | — |
| 4 | `/metrics` endpoint | [04](screenshots/04-metrics-endpoint.png) | [metrics-sample.txt](metrics-sample.txt) |
| 5 | Structured JSON logs with trace IDs (`demo-trace-42` links the error and the request line) | [05](screenshots/05-structured-logs.png) | [api-logs-sample.txt](api-logs-sample.txt) |
| 6 | Kubernetes (kind) deployment, API calls through port-forward, pod logs | [06](screenshots/06-kubernetes-kind.png) | [kubernetes-deploy.txt](kubernetes-deploy.txt) |
| 7 | SAST – gosec: 0 issues | [07](screenshots/07-sast-gosec.png) | [gosec-sast.txt](gosec-sast.txt) |
| 8 | DAST – OWASP ZAP baseline summary (after fix) | [08](screenshots/08-dast-zap-summary.png) | [zap-dast-summary.txt](zap-dast-summary.txt) |
| 9 | DAST – ZAP report **before** fix: 2 Low + 1 Informational | [09](screenshots/09-dast-zap-report-before.png) | [zap-dast-report-before.html](zap-dast-report-before.html) |
| 10 | DAST – ZAP report **after** fix: 0 High/Medium/Low | [10](screenshots/10-dast-zap-report-after.png) | [zap-dast-report.html](zap-dast-report.html) |

## DAST finding and fix

The first ZAP scan reported missing `X-Content-Type-Options` and `Cross-Origin-Resource-Policy` headers (Low) and cacheable responses (Informational). The tracing middleware now sets `X-Content-Type-Options: nosniff`, `Cross-Origin-Resource-Policy: same-origin` and `Cache-Control: no-store` on every response. The re-scan shows 0 failures; the only remaining item is ZAP's informational "Non-Storable Content", which is the intended effect of `no-store`.

Note: the error rate on the dashboard (~30 %) is intentional: the traffic generator deliberately requests missing tasks and sends invalid JSON to show 4xx responses.
