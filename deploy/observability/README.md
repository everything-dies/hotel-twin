# Production Observability — Prometheus, Grafana OSS, OTLP Traces & Zero-PII Repro

`hotel-twin` exports OpenTelemetry metrics, traces, and structured `slog` logs without requiring any proprietary observability SaaS or cloud SDKs in `mtc` core.

## 1. One-Command Local Stack (Zero Account Required)

Start PostgreSQL 17, migrations, `host`, Prometheus, and auto-provisioned Grafana OSS with all 10 panels pre-loaded:

```sh
docker compose --profile obs up --build
```

- **Grafana OSS (auto-loaded 10-panel dashboard, anonymous local Viewer):** `http://127.0.0.1:3000/d/hotel-twin-ops`
- **Prometheus:** `http://127.0.0.1:9091`
- **Raw host metrics:** `http://127.0.0.1:9090/metrics`

## 2. Exported Metrics Catalog & Autoscaling Signals

| Metric Family | Source | What It Measures | Recommended Alert / HPA / KEDA Signal |
|---|---|---|---|
| `unit_runs_total`, `unit_duration_seconds` | `mtc/factory` | Request/worker throughput, error class (`4xx`/`5xx`), latency histogram | SLO burn-rate alerts & p95 latency panels |
| `flow_transitions_total` | `mtc/factory` | Committed durable flow state transitions by feature | Stuck workflow detection |
| `outbox_stalled_deliveries_total` | `mtc/outbox` | Outbox deliveries stalled beyond threshold | Page on sustained `> 0` |
| `outside_calls_total{outcome="open"}` | `mtc/factory` | Circuit-breaker open rejections by downstream service | Downstream outage isolation |
| `mtc_agent_revoked_rejections_total` | `mtc/factory` | Requests blocked for revoked scoped agent credentials | Security anomaly alerting |
| `db_pool_acquired_connections`, `db_pool_idle_connections`, `db_pool_total_connections`, `db_pool_max_connections`, `db_pool_empty_acquires_total`, `db_pool_acquire_duration_seconds_total` | `mtc/platform/host` (`pgxpool.Stat`) | Live PostgreSQL 17 pool saturation & acquire wait time | **Primary KEDA/HPA trigger:** scale out when `rate(db_pool_empty_acquires_total[2m]) > 0` or acquired/max `> 0.75` |
| `mtc_guard_concurrency_limit`, `mtc_guard_in_flight`, `mtc_guard_admitted_total`, `mtc_guard_shed_total`, `mtc_guard_tenant_throttled_total` | `mtc-guard` (via `host.Settings.RegisterMetrics`) | Adaptive AIMD concurrency ceiling, global `503` load sheds, and `429` noisy-neighbor throttles | Alert on sustained `503` load shedding; audit noisy tenants on `429` bursts |

## 3. Distributed Traces (Grafana Tempo, Jaeger, or Sentry OTLP)

`platform/host` uses the global OpenTelemetry `TracerProvider` (`otel.GetTracerProvider()`) and propagates `X-Trace-Id` across HTTP, PostgreSQL transactions, outbox deliveries, and downstream HTTP clients. To export spans to Grafana Tempo, Jaeger, or Sentry OTLP, register an OTLP `sdktrace.TracerProvider` in `cmd/host/main.go` before calling `host.Run`:

```go
// Configure standard OTLP exporter (reads OTEL_EXPORTER_OTLP_ENDPOINT / headers)
// and call otel.SetTracerProvider(tp) before host.Run(...).
```

Exported OTLP/Jaeger JSON traces can also be loaded directly into the interactive WebGL2 X-Ray (`anatomy.html`) to replay exact 4-phase request waterfalls.

## 4. Structured Logs & Zero-PII Bug Reproduction

- **Logs:** `platform.SlogLogger` emits structured `slog` records (`traceId`, `tenant`, `status`, `route`, `caller`) via the map-free `platform.RequestLogger` fast path—ready for Loki, Grafana Alloy, or Sentry Logs at the collector layer.
- **Repro without Impersonation:** Pair error traces with `mtc repro sql <bundle.json>` (FK-preserving PostgreSQL 17 seed SQL) and `mtc repro ts <bundle.json>` (database-free frontend TypeScript mock) to reproduce production bugs locally with zero raw PII.
