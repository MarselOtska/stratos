![STRATOS](docs/banner.svg)

# STRATOS

**One gateway. Every model. Complete visibility.**

A Go-based AI inference gateway with intelligent routing, resilient streaming, budget enforcement and shadow model evaluation.

Send one request through a policy filter, reserve its maximum internal charge and inspect the resulting route, cost and trace. Break the primary mid-stream in an isolated lab and see why the gateway refuses to replay output. No paid credentials required.

![STRATOS overview showing real local mock traffic, inference costs, P95 latency, provider health and recent requests](docs/overview.png)

[Watch the recorded console walkthrough](docs/demo.webm) · [Architecture and tradeoffs](docs/design.md) · [OpenAPI](contracts/openapi.json) · [Verification](docs/verification.md)

## Quick start

Run `docker compose up --build` with Docker Compose v2. Visit [the console](http://localhost:3180) and click **Run sample**. Open **Resilience lab** and run **Stream interruption**. The first chunk survives and there is no second provider call. Try **100 concurrent requests** to inspect admissions against a 1,000 µUSD limit.

The local stack binds to loopback. Demo keys are public. Keep this stack off shared networks.

For native development use Go 1.27.4 and Node 24. Run `make setup`, then `make run` and `make dashboard` in separate terminals. Native mode defaults to an in-memory ledger. Run `make demo` to exercise all eight failures without starting a server. Run `make evaluate` for the deterministic baseline.

```sh
curl -N http://localhost:8787/v1/chat/completions \
  -H 'Authorization: Bearer demo' -H 'Content-Type: application/json' \
  -H 'X-Local-Only: true' -H 'X-Shadow: true' \
  -d '{"model":"stratos-auto","messages":[{"role":"user","content":"Summarize this document"}],"stream":true}'

curl -H 'Authorization: Bearer demo-admin' http://localhost:8787/api/v1/requests
```

## Inspect a fallback

Open **Routing map → Simulate fallback** to run an isolated primary outage. Atlas fails and Cirrus completes the request. The map shows the actual attempt outcomes, and the table explains eligibility, rank, score and maximum estimated charge. Choose **Follow latest** to return to live requests.

![STRATOS routing map showing Atlas failing and Cirrus completing an isolated request](docs/routing.png)

Open a row in **Requests** and choose **View route** to inspect the policy decision recorded at that attempt. Older records without a snapshot are marked explicitly.

## Cost intelligence

Inspect primary and shadow spend by provider and UTC period. Confirmed usage and estimates appear separately. PostgreSQL keeps the cost archive beyond the 500-attempt explorer window. [See the cost console](docs/costs.png).

```sh
curl -H 'Authorization: Bearer demo-admin' 'http://localhost:8787/api/v1/costs?group=month'
```

## Shadow evaluation

Compare each sampled request with its shadow on JSON validity, latency, tokens and cost. Filter by sample run or model direction, or simulate an invalid-JSON regression without touching live results. Shadow input is redacted, so these checks never judge answer correctness. [See the comparison console](docs/shadow.png).

```sh
curl -H 'Authorization: Bearer demo-admin' 'http://localhost:8787/api/v1/evaluations/comparisons'
```

## Request lifecycle

```mermaid
flowchart LR
  A[Client] --> B[Auth and admission] --> C[Eligibility and ranking]
  C --> D[Reserve µUSD] --> E[Provider bulkhead]
  E --> F[Stream or JSON]
  E --> G[Settle attempt]
  G --> H[(PostgreSQL)]
  F -. opt-in .-> I[Redacted local shadow]
  I --> J[Separate ledger]
  H --> K[Next.js console]
```

See the [50 synthetic tasks](scenarios/v1.json), [evaluation baseline](docs/evaluation.json) and [raw k6 smoke measurements](benchmarks/smoke.txt). The mock returns fixed text and fails all 50 language tasks. This provides a negative control for the evaluator. Neither mock represents a trained model.

## Contributing

Run `make test test-race test-integration` and `cd apps/dashboard && npm test` with both servers running. Include a regression test for changes to billing, authorization or streaming. Keep sample data synthetic. Document any change to the compatibility subset or measured behavior.

Maintained by Marsel Otska · [MIT](LICENSE)

The GitHub Actions workflow is supplied as [a template](infrastructure/ci.yml.example). To enable it, place it at `.github/workflows/ci.yml` using an account with workflow write permission.
