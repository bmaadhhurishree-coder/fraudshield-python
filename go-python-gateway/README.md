# FraudShield Gateway — Go + Python

An independent, real-time transaction risk assessment demo. Go handles HTTP ingestion, request limits, upstream timeouts and error translation. Python owns explainable risk rules. No third-party runtime libraries are required.

## Architecture

```mermaid
flowchart LR
    C[Client] -->|POST /v1/transactions| G[Go gateway]
    G -->|POST /score| P[Python scorer]
    P -->|Risk score and reasons| G
    G --> C
```

## Run with Docker Compose

From this directory:

```sh
docker compose up --build
```

Only the Go gateway is published, on localhost:8080. Stop with docker compose down.

Alternatively, in two terminals run `cd python && python3 server.py` and `cd go && go run .`. Requires Python 3.10+ and Go 1.23+.

## Example request

```sh
curl -s http://localhost:8080/v1/transactions \
  -H 'Content-Type: application/json' \
  -d '{"transaction_id":"tx-001","amount_cents":250000,"country":"CA","home_country":"US","device_trusted":false}'
```

Example response:

```json
{"transaction_id":"tx-001","risk_score":100,"decision":"block","reasons":["high_amount","cross_border","untrusted_device"],"rule_version":"1.0"}
```

All amounts are integer cents, with a fixed illustrative USD-cent threshold. Country fields are two uppercase letters (format only, not an ISO membership check). Do not send card numbers or personal information. Scores: 0–39 approve, 40–79 review, 80–100 block. High amount (at least 100,000 cents) adds 40; cross-border adds 30; untrusted device adds 30. The service returns a recommendation, not a payment action.

## Endpoints

- GET /healthz — gateway liveness, not dependency readiness.
- POST /v1/transactions — synchronous scoring; 200 result, 400 invalid input, 413 oversized input, 502 scorer error, 504 timeout.
- Internal Python GET /healthz and POST /score.

## Tests

```sh
(cd go && go test ./...)
(cd python && python3 -m unittest -v)
```

Go tests use a mock upstream and cover validation forwarding, invalid JSON, body limits, failure responses and timeout. Python tests cover risk bands, strict input types and missing fields.

## Security and scope

This is a portfolio MVP, not a production fraud system. It is stateless and does not provide authentication, TLS, persistent idempotency, velocity tracking, ML, rate limiting or an audit store. Before exposing it externally, add service authentication, deployment-grade server/concurrency limits, observability, privacy controls, and validated business rules. Do not use its illustrative rules for real payment decisions without independent validation.

## Next iterations

- Kafka ingestion with event IDs and deduplication.
- PostgreSQL audit store and Redis velocity counters.
- Temporal workflows for human review and replay.
- OpenTelemetry tracing, load testing and CI.
