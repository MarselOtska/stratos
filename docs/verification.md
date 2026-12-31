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

The raw client timings include HTTP, scheduling and provider delay. Differences between runs cannot isolate gateway overhead. To investigate overhead, correlate individual request traces and subtract upstream span time from total server duration. For sustained work, run isolated repetitions with explicit warmup and report rejections separately. Increase RPM, the test budget and pool capacity deliberately before 50, 100 or 500 VUs. These loads, separate feature ablations, CPU, RSS, connections and goroutine profiles were not measured. On Linux use an isolated Docker network or adjust the benchmark URL for host reachability.

## Scope and dependencies

The [frontend inventory](frontend-licenses.txt) lists installed direct dependency versions and license metadata. pgx v5.14.1 is MIT and OpenTelemetry Go v1.48.0 is Apache-2.0. The Docker and npm lockfiles should be reviewed again before release. No full transitive license audit was performed.

Deferred work includes Redis coordination, Testcontainers, shadcn components, Python or judge services, Terraform and cloud rollout. The dashboard uses custom accessible controls, React Flow and ECharts. Add multi-project and per-key assignment, budget comparisons, a durable evaluation history and calibrated quality priors for evaluation-driven production routing.


## Cost archive verification

The generated storage bindings use sqlc 1.30.0 with pgx/v5. Run make generate to refresh them. The generator runs only at development time. PostgreSQL integration tests exercise separate ledger writers, settlement rollback after an archive insert conflict, migration replay and cross-month aggregation. Memory tests verify that 501 settlements remain in the cost report after the first detail is evicted. Playwright switches between daily and monthly groups, selects shadow charges and checks the empty date range and filter reset.

## Routing audit verification

Go tests cover all ten exclusion reasons, unscored excluded models, fallback chronology, deadline failures and interrupted streams. A regression test registers two targets with the same model ID and checks that the disallowed network target receives zero calls. Chromium exercises isolated fallback, returning to latest, inspecting an earlier attempt, and opening a local-only lab route. At 390 px the test checks containment of all six nodes inside the map canvas.

## Shadow evaluation verification

Go tests cover every pair outcome, the populations behind each summary figure, run and direction filters, rejected run IDs, duplicate and legacy records, and a pair whose primary has left the explorer. They also check that prompts and outputs stay out of the report. Chromium filters by run and direction, selects a pair with the keyboard, runs the isolated regression, returns to live results and checks the 390 px layout.
