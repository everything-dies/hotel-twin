# Zero-Cost Live Showcase Deployment Guide (Neon + Fly.io / Railway + Grafana Cloud + Sentry)

This playbook deploys the pre-built multi-architecture `ghcr.io/fernandocamargo/hotel-twin:latest` container onto permanent free tiers with **real PostgreSQL 17 `FORCE ROW LEVEL SECURITY`**, live **Grafana Cloud Public Dashboards**, and **Sentry OTLP** error/trace telemetry—with zero vendor SDKs in `mtc` core.

---

## 1. PostgreSQL 17 + PostGIS 3.5 on Neon (Free Plan: \$0, No Card)

1. Create a PostgreSQL 17 project on [Neon](https://neon.tech) (EU region, e.g. `eu-central-1`).
2. Copy the owner connection string as `SC_MIGRATE_DATABASE_URL` (used only by `/app/migrate`).
3. Open the Neon SQL Editor and create the restricted runtime role with `NOBYPASSRLS` so `FORCE ROW LEVEL SECURITY` is genuinely enforced in production:

```sql
CREATE EXTENSION IF NOT EXISTS postgis WITH SCHEMA public;

CREATE ROLE hotel_twin_app
  LOGIN PASSWORD 'REPLACE_WITH_STRONG_PASSWORD'
  NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION;

GRANT CONNECT ON DATABASE neondb TO hotel_twin_app;
GRANT USAGE ON SCHEMA public TO hotel_twin_app;
```

4. Build `SC_DATABASE_URL` using the `hotel_twin_app` credentials (same host/database/SSL params as `SC_MIGRATE_DATABASE_URL`). `/app/migrate` grants the required table/sequence privileges to the runtime role during migration.

---

## 2. Host Compute on Fly.io or Railway (\$0 Monthly Allowance)

### Option A — Fly.io (`deploy/fly.toml`)

```sh
fly apps create hotel-twin-demo --org personal
fly secrets set \
  SC_DATABASE_URL="postgres://hotel_twin_app:..." \
  SC_MIGRATE_DATABASE_URL="postgres://neondb_owner:..." \
  SC_JWKS_URL="https://YOUR_IDP/.well-known/jwks.json" \
  SC_JWT_ISSUER="https://YOUR_IDP/" \
  SC_JWT_AUDIENCE="hotel-twin" \
  OTEL_EXPORTER_OTLP_ENDPOINT="https://otlp-gateway-prod-eu-west-2.grafana.net/otlp" \
  OTEL_EXPORTER_OTLP_HEADERS="Authorization=Basic%20BASE64_INSTANCE_ID_COLON_TOKEN" \
  --app hotel-twin-demo

fly deploy -c deploy/fly.toml --image ghcr.io/fernandocamargo/hotel-twin:latest --app hotel-twin-demo
```

`deploy/fly.toml` runs `/app/migrate` automatically as `release_command`, exposes only port `8080` over HTTPS, and keeps `/livez`, `/readyz`, and `/metrics` isolated on private port `9090`.

### Option B — Railway (`deploy/railway.toml`)

1. Create a new Railway service from Docker Image `ghcr.io/fernandocamargo/hotel-twin:latest` (or connect the GitHub repo using `deploy/railway.toml`).
2. Set the environment variables listed above plus `SC_HOST_NAME=hotel-twin`, `SC_LISTEN_ADDR=:8080`, `SC_OPS_ADDR=:9090`, `SC_REGION=eu`, `SC_ENVIRONMENT=prod`, `SC_DRAIN_DELAY=5s`, `SC_SHUTDOWN_TIMEOUT=15s`, `SC_JOB_TIMEOUT=30s`.
3. Configure the public domain target port to `8080` and healthcheck path to `/readyz` on port `9090`.

---

## 3. Live Public Grafana Dashboard & Sentry OTLP (\$0 Forever)

### Grafana Cloud Free (Metrics + Traces + Public Read-Only Dashboard)

1. Create a free stack at [Grafana Cloud](https://grafana.com/products/cloud/) (no credit card; hard-capped at 10k active Prometheus series + 50 GB traces/logs/profiles).
2. Run a tiny Grafana Alloy sidecar/machine using [`deploy/observability/alloy.river`](observability/alloy.river) (or the vendor-neutral OpenTelemetry Collector [`deploy/observability/otel-collector.yaml`](observability/otel-collector.yaml)) pointing `HOTEL_TWIN_OPS_TARGET` at the host's private `:9090` address.
3. Import [`deploy/observability/grafana-dashboard.json`](observability/grafana-dashboard.json) into Grafana Cloud and load [`deploy/observability/alerts.yml`](observability/alerts.yml) as Prometheus alert rules.
4. Click **Share → Public dashboard → Enable** to mint a read-only public URL (zero login, zero write surface, never exposes `:9090/metrics` to the internet).
5. Enable a lightweight **Grafana Synthetic Monitoring** API check (included in the free tier) polling `GET /health` or a public read route every 30s so live latency and `db_pool_*` graphs stay populated continuously.

### Sentry OTLP (Sponsored OSS Org)

`hotel-twin` activates standard OTLP/HTTP trace export automatically whenever `OTEL_EXPORTER_OTLP_ENDPOINT` (or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`) is set—no Sentry Go SDK required in core. To fan out traces to both Grafana Cloud and Sentry simultaneously, run [`deploy/observability/otel-collector.yaml`](observability/otel-collector.yaml) and add `otlphttp/sentry` to `service.pipelines.traces.exporters` with your Sentry project's OTLP endpoint and `x-sentry-auth` header.

---

## 4. Open-Source Infrastructure & Observability Sponsorships

Once the live URL and public Grafana dashboard are running, you have live OSS production infrastructure ready for:

- **Neon Open Source Program** — up to \$5,000/yr in PostgreSQL credits + GitHub Sponsors referrals.
- **Datadog for Open Source Projects** — free full Datadog account for monitoring live OSS infrastructure (`otlphttp/datadog` is pre-wired in `otel-collector.yaml`).
- **Honeycomb for Builders** — free Pro tier for OpenTelemetry-native OSS projects (`otlphttp/honeycomb` is pre-wired in `otel-collector.yaml`).
- **Railway Open Source Partner Program** (`railway.com/partners`) — publish a 1-click `hotel-twin` deploy template.
