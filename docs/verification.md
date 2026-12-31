# Verification report

Local run on 30 December 2026, Apple M4, macOS 27.3.1, Go 1.27.4 darwin/arm64, Node 24.13.0.

| Check | Result |
|---|---|
| Go tests, vet and race detector | Passed |
| PostgreSQL 17 Alpine disposable database | Passed concurrent admission and duplicate settlement |
| Production Next.js build and strict type checking | Passed |
| Chromium Playwright | Passed on native and Compose stacks, including keyboard details and 390 px layout |
| Docker builds and service health | Gateway and dashboard built with OrbStack buildx. Compose started the built images on alternate loopback ports. PostgreSQL, gateway and dashboard passed health checks. |
| k6 smoke | Five modes passed response checks, raw output in [smoke.txt](../benchmarks/smoke.txt) |
| Rule fixtures | 50 expected answers accepted and empty objects rejected. The fixed mock scored 0/50 on the prompts. |

Run make demo to repeat the checks below. Each creates a new local server. Injected failures cannot reach network providers.

1. Offline Atlas fails, Cirrus completes.
2. A one-second delay exceeds a 15 ms attempt deadline and falls back. The failed latency enters the EWMA.
3. Zero budget rejects before inference.
4. A simulated network primary receives zero calls under local-only privacy.
5. The first chunk appears once, then an explicit interruption without replay.
6. Primary JSON parses and malformed shadow JSON fails.
7. One hundred contenders leave no pending balance and stay within 1,000 µUSD. Actual admission counts vary.
8. The lab advances a breaker deadline, observes open and half-open, and closes after success.

The fuzz target runs seeds under go test. For a longer run use go test ./internal/gateway -fuzz FuzzRequest -fuzztime 30s. The PostgreSQL test uses Docker CLI isolation. No hosted CI results, remote model behavior or paid billing were verified.

## Benchmark protocol

Start make run and go run ./cmd/mock-provider separately. On macOS with OrbStack run DURATION=2s VUS=10 make benchmark to reproduce the smoke configuration. The k6 image digest is pinned. Each mode runs sequentially with no warmup. Payload contains one user message with the four-byte text ping, 256 output cap and a stream flag. Direct calls reach the standalone 24 ms mock. Pinned requests use the in-process 24 ms mock with admission, accounting and telemetry enabled. Auto can choose either 24 ms or 9 ms. Stream checks DONE and shadow requests opt in to best-effort background work. The native run used the in-memory ledger and no OTLP export.

The raw client timings include HTTP, scheduling and provider delay. Differences between runs cannot isolate gateway overhead. To investigate overhead, correlate individual request traces and subtract upstream span time from total server duration. For sustained work, run isolated repetitions with explicit warmup and report rejections separately. Increase RPM, the test budget and pool capacity deliberately before 50, 100 or 500 VUs. Separate feature ablations and connection counts were not measured. On Linux use an isolated Docker network or adjust the benchmark URL for host reachability.

### Higher concurrency

Run on 31 December 2026 with 10 seconds per mode, one repetition, no warmup and the in-memory ledger. The gateway used RPM=1000000000, LIMIT_MICRO_USD=1000000000 and POOL_SLOTS=1000. Raw output is in [load.txt](../benchmarks/load.txt).

The machine was heavily loaded by unrelated containers and applications. One-minute load averages before each group were 134, 80 and 46 on an M4. Read these figures as a correctness check under contention. They do not support comparing modes or estimating gateway overhead or capacity.

| VUs | Mode | Requests/s | Median | p95 | Failed | Peak CPU | Peak RSS | Peak goroutines |
|---|---|---|---|---|---|---|---|---|
| 50 | direct | 1,207 | 29.63ms | 88.04ms | 0 of 12,124 | - | - | - |
| 50 | pinned | 1,402 | 30.42ms | 61.55ms | 0 of 14,062 | 25.7% | 23.8 MiB | 106 |
| 50 | auto | 865 | 42.2ms | 131.71ms | 0 of 8,751 | 26.8% | 23.0 MiB | 106 |
| 50 | stream | 1,138 | 33.07ms | 91.26ms | 0 of 11,428 | 37.6% | 23.5 MiB | 106 |
| 50 | shadow | 1,570 | 28.27ms | 49.16ms | 0 of 15,736 | 30.0% | 26.1 MiB | 109 |
| 100 | direct | 2,516 | 28.21ms | 71.55ms | 0 of 25,218 | - | - | - |
| 100 | pinned | 2,654 | 29.27ms | 59.64ms | 0 of 26,659 | 47.8% | 29.4 MiB | 206 |
| 100 | auto | 2,252 | 32.65ms | 93.4ms | 0 of 22,625 | 44.3% | 29.3 MiB | 204 |
| 100 | stream | 1,160 | 40.31ms | 308.43ms | 0 of 11,818 | 41.7% | 29.4 MiB | 206 |
| 100 | shadow | 2,080 | 32.99ms | 111ms | 0 of 20,864 | 41.2% | 29.2 MiB | 207 |
| 500 | direct | 12,581 | 25.7ms | 59.59ms | 0 of 127,606 | - | - | - |
| 500 | pinned | 6,084 | 29.69ms | 237.14ms | 0 of 81,613 | 143.8% | 57.3 MiB | 899 |
| 500 | auto | 1,073 | 40.53ms | 321.42ms | 2 of 36,500 | 104.4% | 49.8 MiB | 673 |
| 500 | stream | 2,824 | 45.16ms | 667.17ms | 0 of 32,244 | 105.9% | 51.2 MiB | 686 |
| 500 | shadow | 783 | 152.21ms | 1.05s | 0 of 13,475 | 38.3% | 49.3 MiB | 533 |

Direct calls bypass the gateway, so their resource columns are omitted. CPU is the highest ps reading, which is a decaying average. For the two failures k6 reported one EOF and one closed idle connection. Their cause was not investigated.

## Scope and dependencies

The [frontend inventory](frontend-licenses.txt) lists installed direct dependency versions and license metadata. pgx v5.14.1 is MIT and OpenTelemetry Go v1.48.0 is Apache-2.0. The Docker and npm lockfiles should be reviewed again before release. No full transitive license audit was performed.

Deferred work includes Redis coordination, Testcontainers, shadcn components, Python or judge services and cloud rollout. The dashboard uses custom accessible controls, React Flow and ECharts. Add multi-project and per-key assignment and calibrated quality priors for evaluation-driven production routing. Savings scenarios reprice the selected tokens using current configured rates; they do not measure savings from switching real models.


## Cost archive verification

The generated storage bindings use sqlc 1.30.0 with pgx/v5. Run make generate to refresh them. The generator runs only at development time. PostgreSQL integration tests exercise separate ledger writers, settlement rollback after an archive insert conflict, migration replay and cross-month aggregation. Memory tests verify that 501 settlements remain in the cost report after the first detail is evicted. Playwright switches between daily and monthly groups, selects shadow charges and checks the empty date range and filter reset.

## Routing audit verification

Go tests cover all ten exclusion reasons, unscored excluded models, fallback chronology, deadline failures and interrupted streams. A regression test registers two targets with the same model ID and checks that the disallowed network target receives zero calls. Chromium exercises isolated fallback, returning to latest, inspecting an earlier attempt, and opening a local-only lab route. At 390 px the test checks containment of all six nodes inside the map canvas.

## Shadow evaluation verification

Go tests cover every pair outcome, the populations behind each summary figure, run and direction filters, rejected run IDs, duplicate and legacy records, and a pair whose primary has left the explorer. They also check that prompts and outputs stay out of the report. Chromium filters by run and direction, selects a pair with the keyboard, runs the isolated regression, returns to live results and checks the 390 px layout.

On 31 December 2026 a PostgreSQL test stored 1,003 shadow records and read them back in three pages. It checks order, page edges inside groups with equal timestamps, archive-wide filters, legacy counts and rejected cursors. All five Playwright tests passed against a native gateway and PostgreSQL 17. The paging test uses stubbed responses. A separate check opened page two of about 1,200 seeded records in Chrome at 1440, 820 and 390 px. The container images were not rebuilt for this change because the local Docker engine was overloaded.

## Observability and local deployment verification

On 31 December 2026, `make test test-race`, `make test-integration`, strict TypeScript checking, and Go formatting checks passed. Telemetry tests cover request statuses, fallback counts, streaming flushes and TTFT, cumulative histogram buckets, dropped shadows, span names, and exclusion of prompt content from metrics and spans.

OpenTofu validated and applied the local Docker stack with public demo credentials after restarting OrbStack and selecting its matching Docker context and builder. Both images built successfully; a subsequent plan reported no changes. All four Playwright tests passed against this PostgreSQL-backed deployment, including savings scenarios, keyboard interactions, routing, shadow comparisons and mobile layout. No cloud deployment or paid provider was used.

The benchmark runner was checked with a stub Docker command: it runs all requested modes and returns a nonzero exit status if k6 fails. The two failures in the earlier high-concurrency measurements remain unexplained; the successful functional checks above do not resolve them.
