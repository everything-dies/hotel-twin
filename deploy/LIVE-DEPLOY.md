# Zero-Cost Live Showcase Deployment Guide (Neon + Fly.io / Railway + Grafana Cloud + Sentry)

This playbook deploys the pre-built multi-architecture `ghcr.io/fernandocamargo/hotel-twin:latest` container onto permanent free tiers with **real PostgreSQL 17 `FORCE ROW LEVEL SECURITY`**, live **Grafana Cloud Public Dashboards**, and **Sentry OTLP** trace telemetry—with zero vendor SDKs in `mtc` core.

Setting `HOTEL_TWIN_STANDALONE=true` enables self-contained showcase defaults (baked `/app/flags/dataset.json`, loopback JWKS/audit stub, and logging queue/topic sinks) so the full 229-endpoint host boots against PostgreSQL 17 with only **three** required environment variables (`HOTEL_TWIN_STANDALONE`, `SC_DATABASE_URL`, `SC_MIGRATE_DATABASE_URL`). Any explicitly set `SC_*` variable overrides its standalone default.

---

## 1. PostgreSQL 17 + PostGIS 3.5 on Neon (Free Plan: \$0, No Card)

1. Create a PostgreSQL 17 project on [Neon](https://neon.tech) (EU region, e.g. `eu-central-1`).
2. Copy the **direct (non-`-pooler`)** owner connection string as `SC_MIGRATE_DATABASE_URL`.
   > **Important:** Both `SC_MIGRATE_DATABASE_URL` and `SC_DATABASE_URL` must use Neon's **direct** endpoint (not `-pooler`), because `/app/migrate` uses session `pg_advisory_lock` and `/app/host` verifies pinned session mode at boot (`CheckSessionMode`).
3. Open the Neon SQL Editor and run this one-time bootstrap. Because Neon's `neondb_owner` is a non-superuser (`rolsuper = false`) with `CREATEROLE`, PostgreSQL 17 requires explicit `WITH SET TRUE` membership in `service_contracts_owner` before migrations execute `SET LOCAL ROLE service_contracts_owner`, and migrations grant table privileges to `service_contracts_app`:

```sql
CREATE EXTENSION IF NOT EXISTS postgis WITH SCHEMA public;

DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'service_contracts_owner') THEN
    CREATE ROLE service_contracts_owner NOLOGIN;
  END IF;
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'service_contracts_app') THEN
    CREATE ROLE service_contracts_app
      LOGIN PASSWORD 'REPLACE_WITH_STRONG_PASSWORD'
      NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION;
  END IF;
END
$$;

GRANT service_contracts_owner TO neondb_owner WITH SET TRUE;
GRANT CONNECT ON DATABASE neondb TO service_contracts_app;
GRANT USAGE ON SCHEMA public TO service_contracts_app;
```

4. Build `SC_DATABASE_URL` using the `service_contracts_app` credentials and the **same direct Neon host** (`?sslmode=require`).

---

## 2. Host Compute on Fly.io or Railway (\$0 Monthly Allowance)

### Option A — Fly.io (`deploy/fly.toml`)

```sh
fly apps create hotel-twin-demo --org personal
fly secrets set \
  SC_DATABASE_URL="postgres://service_contracts_app:PASSWORD@ep-...neon.tech/neondb?sslmode=require" \
  SC_MIGRATE_DATABASE_URL="postgres://neondb_owner:PASSWORD@ep-...neon.tech/neondb?sslmode=require" \
  OTEL_EXPORTER_OTLP_TRACES_ENDPOINT="https://YOUR_OTLP_ENDPOINT/v1/traces" \
  OTEL_EXPORTER_OTLP_HEADERS="Authorization=Basic%20BASE64_CREDENTIALS" \
  --app hotel-twin-demo

fly deploy -c deploy/fly.toml --image ghcr.io/fernandocamargo/hotel-twin:latest --app hotel-twin-demo
```

`deploy/fly.toml` sets `HOTEL_TWIN_STANDALONE = "true"`, runs `/app/migrate` automatically as `release_command`, exposes only port `8080` over HTTPS, and keeps `/metrics` isolated on private port `9090`.

### Option B — Railway (1-Click / Image Deploy)

1. Create a new Railway service from Docker Image `ghcr.io/fernandocamargo/hotel-twin:latest`.
2. Set the service variables:
   - `HOTEL_TWIN_STANDALONE=true`
   - `PORT=8080` (keeps Railway's public proxy and healthcheck on `:8080`, never exposing private `:9090/metrics`)
   - `SC_DATABASE_URL` (direct Neon URL for `service_contracts_app`)
   - `SC_MIGRATE_DATABASE_URL` (direct Neon URL for `neondb_owner`)
   - Optional: `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` and `OTEL_EXPORTER_OTLP_HEADERS`
3. In Railway Service Settings, set **Pre-Deploy Command** to `/app/migrate`, **Healthcheck Path** to `/readyz` (served directly on `:8080` alongside `/livez`), and **Public Target Port** to `8080`. Keep `SC_OPS_ADDR=:9090` private for a companion Grafana Alloy service scraping `<service>.railway.internal:9090/metrics`.

---

## 3. Live Public Grafana Dashboard & Sentry OTLP (\$0 Forever)

### Grafana Cloud Free (Metrics + Traces + Public Read-Only Dashboard)

1. Create a free stack at [Grafana Cloud](https://grafana.com/products/cloud/) (no credit card; hard-capped at 10k active Prometheus series + 50 GB traces/logs/profiles).
2. Run a tiny Grafana Alloy sidecar/service using [`deploy/observability/alloy.river`](observability/alloy.river) (or the vendor-neutral OpenTelemetry Collector [`deploy/observability/otel-collector.yaml`](observability/otel-collector.yaml)) pointing `HOTEL_TWIN_OPS_TARGET` at the host's private `:9090` address (`hotel-twin-demo.internal:9090` on Fly.io or `<service>.railway.internal:9090` on Railway).
3. Import [`deploy/observability/grafana-dashboard.json`](observability/grafana-dashboard.json) into Grafana Cloud and load [`deploy/observability/alerts.yml`](observability/alerts.yml) as Prometheus alert rules.
4. Click **Share → Public dashboard → Enable** to mint a read-only public URL (zero login, zero write surface, never exposes `:9090/metrics` to the internet).
5. Enable a lightweight **Grafana Synthetic Monitoring** API check (included in the free tier) polling `GET /readyz` every 30s so live latency and `db_pool_*` graphs stay populated continuously.

### Sentry OTLP (Direct Trace Ingestion, Zero Vendor SDK)

`hotel-twin` activates standard OTLP/HTTP trace export automatically whenever `OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` is set. Point directly at Sentry's OTLP traces endpoint (from Project Settings → Client Keys) with `OTEL_EXPORTER_OTLP_HEADERS="x-sentry-auth=sentry sentry_key=<PUBLIC_KEY>"`, or use [`deploy/observability/otel-collector.yaml`](observability/otel-collector.yaml) to fan out simultaneously to Grafana Cloud, Sentry OTLP, and Honeycomb.

---

## 4. Open-Source Infrastructure & Observability Sponsorships

- **Apply immediately (no live deploy gate):**
  - **Neon Open Source Program** (`https://neon.com/programs/open-source`) — up to \$5,000/yr in PostgreSQL credits + GitHub Sponsors payouts.
  - **Honeycomb for Builders** (`https://www.honeycomb.io/honeycomb-for-builders`, select **Pro Bronze**) — free `Pro500` in perpetuity for Apache-2.0 OpenTelemetry projects.
- **Apply once the live 1-click template is verified:**
  - **Railway Open Source Partner Program** (`https://railway.com/partners`) — publish the tested 1-click `hotel-twin` template for 15–25% recurring usage share.
- **After external EU Go team pilot letters / 1-year maturity:**
  - **Sovereign Tech Fund** (`https://apply.sovereign.tech`) and **Datadog for Open Source Projects** (`https://www.datadoghq.com/partner/open-source/`, requires ≥1 yr age, ≥5 contributors, ≥2 orgs).
