# hotel-twin

**[Live Interactive System Anatomy X-Ray → `fernandocamargo.github.io/hotel-twin`](https://fernandocamargo.github.io/hotel-twin/)** (auto-built from `go tool mtc -anatomy` via GitHub Actions; also serves [`openapi.json`](https://fernandocamargo.github.io/hotel-twin/openapi.json), [`client.ts`](https://fernandocamargo.github.io/hotel-twin/client.ts), and [`anatomy.json`](https://fernandocamargo.github.io/hotel-twin/anatomy.json))

A 229-endpoint, 80-table multi-tenant Go backend reference service built on [`github.com/everything-dies/mechanization-takes-command`](https://github.com/everything-dies/mechanization-takes-command) (`mtc@v0.5.1`), PostgreSQL 17, PostGIS 3.5, `sqlc`, and River.

This repository consumes the published `mtc` Go module directly with **zero `replace` directives** (`GOWORK=off`). Every feature lives under `features/<name>/` as a `feature.json` declaration, handwritten Go decisions in `contracts.go`, and generated zero-reflection wiring in `zz_generated.go`.

## Footprint

- **229 / 229** route-backed endpoints across all six `mtc` contract kinds (`http`, `saga`, `flow`, `consumer`, `projection`, `schedule`)
- **80** relational domain tables with reversible migrations, forced PostgreSQL 17 Row-Level Security (`FORCE ROW LEVEL SECURITY`), deferred cyclic foreign keys, and PostGIS 3.5 geometry support
- **12,362** lines across 229 `contracts.go` files (**54.0** avg handwritten Go lines/endpoint) + **2,240** lines across 229 `feature.json` files (**9.8** avg JSON lines/endpoint)
- **0** `golangci-lint` (`v2.16.0`) issues, **0** `staticcheck` (`v0.8.2`) issues, **0** `//nolint` directives
- **Zero-drift generated specs, TypeScript SDK & interactive anatomy:** [`anatomy.html`](anatomy.html) (single-file zero-CDN WebGL2 constellation, 5-column blast-radius, Schema & FORCE RLS atlas, static contention/forensics heatmap, embedded OpenAPI 3.1 workbench, and 4-phase Request/OTel span waterfall with embedded live PostgreSQL 17 trace preset via `go tool mtc -anatomy -anatomy-trace`), [`openapi.json`](openapi.json) (OpenAPI 3.1.0, 244 operations across 175 paths, 312 resolved Go schemas via `go tool mtc -openapi`), [`client.ts`](client.ts) (3,818-line zero-dependency strict TypeScript `fetch` client via `go tool mtc -ts-client`), and [`topology.mmd`](topology.mmd) (via `go tool mtc -graph`) — all verified zero-diff in CI alongside `go tool mtc -audit` and `go tool mtc -lint-migrations`
- **Compiler-driven forensics dogfooded:** `store/migrations/00015_index_foreign_keys.sql` adds leading btree indexes for all 50 `UNINDEXED_FK` edges caught statically by `go tool mtc -anatomy` (verified via `go tool mtc -anatomy-diff`: `73 → 23` findings, `-50 MEDIUM`).

## Commit Structure

The Git history mirrors how day-to-day feature PRs look in an `mtc` service — each commit adds a coherent domain slice, schema migration, or workflow family without hand-editing router registration, auth middleware, transaction wrappers, or outbox plumbing:

- `feat(store)` — domain schema migrations (`00011`–`00014`) with forced RLS and reversible downs
- `feat(catalog,quotes,sandbox)` — 35 `F01`/`F02`/`F08`/`F22` endpoints
- `feat(reads)` — 26 `F03` single-item reads
- `feat(lists)` — 33 `F04` bounded multi-table lists and previews (including shared seasonal catalogs)
- `feat(search,files,portal)` — 21 `F05`/`F06`/`F07`/`F15`/`F21` endpoints (signed file URLs, multipart uploads, HMAC partner portal)
- `feat(rules)` — 34 `F09`/`F10` creates and `If-Match` (`428`/`412`) updates + 27 `F11` guarded deletes and link cleanups
- `feat(workflows)` — 25 `F12`–`F18` workflow endpoints (compensating sagas, durable flows with DB row guards and review gates, regional multi-tenant `fanout: "tenants"`, serializable tracked processes, and audited outbox replay)

## Verification

Requires Go 1.27.5, a C compiler, and a disposable PostgreSQL 17 / PostGIS 3.5 server (set `STORETEST_DATABASE_URL` to an administrative connection string, or leave it unset with Docker running so `storetest` manages a container automatically):

```sh
./verify.sh
./lint.sh
```

`./verify.sh` runs `go generate ./...` twice (asserting byte-identical generation), `go build ./...`, `go vet ./...`, and `go test -race -count=1 -p 1 ./...` against live PostgreSQL 17. `./lint.sh` runs pinned `golangci-lint v2.16.0` and `staticcheck v0.8.2` using `.golangci.yml`.

## License

Licensed under [Apache-2.0](LICENSE).
