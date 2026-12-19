# Presentation outline — approximately 10 minutes

1. **Goal and requirements (1 min):** introduce the task API and map the work to the project rubric.
2. **Architecture and API demo (2 min):** show the Go server, CRUD requests, health check, and in-memory storage limitation.
3. **Container and Kubernetes (2 min):** explain the non-root image, Compose stack, deployment/service, probes, and local port-forward.
4. **CI/CD and security (2 min):** show the Actions workflow: tests, go vet, gosec, ZAP, Trivy, kind deployment, and optional Docker Hub publish.
5. **Observability (2 min):** generate requests, inspect JSON logs and request IDs, query `/metrics`, and show Grafana panels.
6. **Lessons and Q&A (1 min):** discuss persistence and production hardening as next steps; answer questions.

Before presenting, replace planned pipeline evidence with screenshots or links from a successful run and demonstrate a real classmate review exchange.
