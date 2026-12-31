# Design decisions

## Boundaries and compatibility

One deployment represents one tenant and one default project. API and admin keys grant inference and operator access respectively. A shared database means a shared ledger. There is no tenant selector. Use separate deployments and databases for isolation. Operator endpoints and Prometheus require the admin key. The console sends demo-admin until a tab-specific key is supplied. For deployment, replace both keys using a secret manager, restrict ingress, terminate TLS, remove demo defaults, add identity-based authorization and audit administrative writes. Never put paid keys in the browser.

The chat subset accepts plain user, system and assistant text. Unknown fields fail closed. Max output defaults to 256, capped at 8192. Single-choice JSON and content-delta SSE are supported. Select json_object for JSON mode. No images, logprobs, multi-turn tool results, streaming tools, SDK parity or schema guarantees. A final streaming error replaces DONE on provider interruption. Tool definitions are forwarded for eligible non-stream models only. No tool executor exists.

The two in-process deterministic providers always start enabled. Atlas delays 24 ms and Cirrus 9 ms. To target Ollama set OLLAMA_URL and OLLAMA_MODEL and request that model explicitly. Arbitrary network endpoints are outside the local trust boundary. OpenAI and Anthropic use their OpenAI-compatible endpoints via OPENAI_API_KEY and ANTHROPIC_API_KEY. Both require non-demo gateway credentials. Model names, rates and capabilities are examples. Validate against your account before enabling. Configured network models can enter automatic routing, including fallback. A zero-cost Ollama entry excludes hardware and power. The mock models can answer auto requests even with cloud keys configured. Keep the demo separate from applications.

## Selection

Before scoring, intersect the explicit model, privacy header, policy allowlist, local flag, format and tool requirements, context bound, latency ceiling, circuit and available ledger balance. An empty allowlist permits all registered providers. Positive latency ceilings reject unmeasured candidates. Policy weights must sum to one. The default score is

    .40 quality + .25 latencyUtility + .25 costUtility + .10 reliability

Latency utility is 500/(500+EWMA milliseconds), cost utility is 10000/(10000+reserved microdollars). Reliability is an EWMA of successes with alpha 0.2. Latency starts at the first observation. Unknown utilities start at zero. Quality is a static demo prior, not an evaluation result. Priority and capability modes use registration order after eligibility. Weighted sampling sorts independent U^(1/weight) keys. All initial weights are one. Policy changes and measurements are process-local. GET and PUT /api/v1/policy exchange the whole policy object.

### Routing audit

The admin requests and routing-decisions endpoints expose Decision on new settled attempts. Each candidate records the model, provider, pre-dispatch circuit state and maximum estimate in microdollars. Only eligible candidates receive a score and one-based rank. The first failing constraint is recorded for each exclusion. A score of zero is valid for priority and capability routing. Dispatch uses the original target index within the eligible registry snapshot so identical model names cannot redirect a request across provider boundaries.

The first failed attempt records only what was known at settlement. A subsequent fallback records both outcomes. The map follows the latest settled attempt every five seconds or pins an explicit snapshot from the explorer or lab. Edges illustrate recorded outcomes. They do not measure packet timing. A failed stream has no completed response edge. An unused candidate may have been eligible despite never receiving a call. Shadow snapshots include only the alternative targets permitted by the shadow prefilter. Requests rejected before any attempt have no settled event. Older events lack a Decision, so the console never reconstructs them from current policy.

Each target has 32 non-queued slots. One half-open probe is admitted after cooldown. The gateway considers the top two candidates, at most once each. Fallback follows transport errors, 429, 5xx or injected retryable errors, with exponential delay plus jitter and Retry-After bounded by the outer deadline. No fallback after emitting content or for requests with tools. Explicit model pinning limits alternatives. The fixed minute rate limit applies per process. Health is passive. A previous in-flight completion can affect a circuit after another call trips it.

## Accounting and shadows

Limits are lifetime microdollars per primary or shadow ledger. For each attempt, reserve (normalized JSON bytes + 128) × input rate + max_tokens × output rate. This conservative heuristic is not a provider tokenizer. Atlas uses 2/6 and Cirrus 1/2 microdollars per input/output token. Network rates are illustrative. No cache discount. Confirmed token counts within the reservation envelope settle at the configured rates. Unconfirmed or out-of-envelope network usage consumes the whole hold. Mock interruptions charge emitted output. External bills can differ. This is an internal admission cap, not invoice reconciliation.

In memory, the ledger retains daily aggregates and a recent attempt window under a mutex. PostgreSQL uses SELECT FOR UPDATE per ledger. The transaction inserts an immutable usage event and settles the JSONB account together. An archive write failure rolls both changes back, leaving the reservation held. Duplicate settlement of a completed attempt is a no-op. New client submissions receive fresh IDs. A crash can strand holds. Reconcile them against provider records before releasing funds.

The request explorer retains the latest 500 attempts per ledger. Migration 002 copies all remaining detailed events from older installations on startup. It cannot reconstruct earlier evicted records. The dashboard identifies lifetime charges missing from the archive. PostgreSQL stores future events beyond the explorer window. Plan a retention policy and partition the archive before high-volume deployment. Account mutations still rewrite a bounded JSONB document. Reads use a plain SELECT. Report totals and lifetime snapshots are separate reads and can differ during active writes.

GET /api/v1/costs and /api/v1/usage expose the same report. Query group=day or group=month. Optional from and until accept YYYY-MM-DD. The UTC interval includes from and excludes until. The console's Through field instead includes the selected day or month. Reports group attempts by their start time, ledger, project, credential label, provider and model. The current deployment has one default project. Credential labels describe the ledger and do not identify individual API keys. Money is in integer microdollars. Confirmed cost means provider-reported usage multiplied by demo prices. It does not represent a confirmed vendor invoice. Reserved is the sum of original holds, not current outstanding liabilities. The console downloads the aggregate history and filters it locally. Use bounded API dates for large archives.

X-Shadow: true requests sampling after primary success. Four background slots, an independent timeout and a separate ledger bound work. Saturation skips samples. Only the alternative in-process mock can receive a shadow. All message content becomes [redacted]. Tool-bearing requests are skipped. This is a structure and operational comparison only. Redaction precludes comparing answer meaning. Each new shadow event stores a compact pair of measurements without text, so the comparison survives after the primary leaves the 500-attempt window. PostgreSQL keeps every shadow record. The comparison endpoint returns pages of 500, newest first, ordered by start time and attempt ID, and the Next cursor opens the following older page. Run and direction filters search the whole archive. The summary, filter choices and count of older records describe one page, not all time. Each page is a separate read. A slow shadow that settles after newer ones can join a page already viewed. A filter with few matches scans the shadow archive and returns 503 after three seconds. Add an index on the run before that matters. In-memory mode keeps only the latest 500 attempts and has no older pages. JSON is scored only when the request asked for it. Failed shadows count as failures and are excluded from the pass rate and deltas. Redacted input is usually shorter than the original, so token and cost deltas do not predict the cost of switching models. JSON validity checks syntax, not adherence to a schema. The offline fixture suite separately checks exact labels, numeric tolerance, expected fields, keywords and forbidden phrases. Tool selection is assessed as a textual choice. Keyword matches can accept incorrect answers. The Wilson interval describes binary outcomes under independent sampling assumptions. These synthetic tasks do not estimate general model quality.

## Reference notes

The following project READMEs were consulted during implementation.

| Reference | Design implication |
|---|---|
| [LiteLLM](https://github.com/BerriAI/litellm) | Broad normalized provider and routing surface. STRATOS deliberately restricts request fields and models. |
| [Portkey](https://github.com/Portkey-AI/gateway) | Provider fallback and pricing catalogs inform the distinction between routing and versioned billing inputs. STRATOS ships illustrative rates only. |
| [Bifrost](https://github.com/maximhq/bifrost) | Go gateway and operational controls. This demo exposes small local pools and a separate failure harness. |
| [Envoy AI Gateway](https://github.com/envoyproxy/ai-gateway) | Kubernetes traffic policy and token-aware governance are useful at fleet scale. Here net/http owns admission and process-local limits. |
| [Langfuse](https://github.com/langfuse/langfuse) | Tracing and evaluation are separate from transport success. STRATOS retains metadata and local deterministic comparisons. |
| [Ollama](https://github.com/ollama/ollama) | Local model serving via a network endpoint. Operators must decide whether its host is trusted. |
| [vLLM](https://github.com/vllm-project/vllm) | Model serving, batching and accelerators remain upstream concerns. |
| [OpenTelemetry Go](https://github.com/open-telemetry/opentelemetry-go) | Use OTLP spans with stable operation names and avoid raw content. |
| [k6](https://github.com/grafana/k6) | Reproducible virtual-user tests with response checks. No cross-project ranking. |

## Operations

Use docker compose -f docker-compose.yml -f infrastructure/observe.yml up --build for the optional telemetry overlay. Grafana starts on localhost port 3300 with the Prometheus source and the STRATOS operations dashboard provisioned. Its admin login is the image default, so keep the loopback binding. Jaeger UI uses localhost port 16686.

Each inference request produces a gateway span with children for authentication and the primary attempt chain. Under primary and shadow sit route, budget.reserve, provider, budget.settle and retry.wait spans. Failed spans carry a fixed description because an upstream error can quote content.

| Metric | Meaning |
|---|---|
| stratos_requests_total by code, stratos_requests_active | Inference requests including rejections (401, 402, 429, 503) |
| stratos_request_duration_seconds | Server time per inference request, rejections included |
| stratos_attempt_duration_seconds, stratos_ttft_seconds | Provider time and streaming first token by ledger, provider and model |
| stratos_fallbacks_total by ledger | Attempts dispatched to a candidate other than the first ranked |
| stratos_shadow_dropped_total, stratos_shadow_rejected_total | Sampled shadows not started because workers were busy, and shadows refused by policy, budget or provider availability |
| stratos_evaluations_total by result | Shadow comparison outcomes |
| stratos_attempts_total, stratos_errors_total, stratos_latency_ewma_ms, stratos_circuit | Pool state by provider and model |
| stratos_spend_microdollars, stratos_shadow_active, stratos_goroutines, stratos_heap_bytes | Current process and ledger state |

Labels hold configured names and fixed outcomes only, so clients cannot create series. Counters are process-local and restart at zero. Add storage alerts, distributed rate limits and admission fairness before a shared rollout.

[infrastructure/terraform](../infrastructure/terraform/main.tf) runs PostgreSQL, the gateway and the console on the local Docker engine with supplied credentials. It creates no cloud resources. The credentials are stored in plain text in Terraform state, so keep that state private.

With Docker running, use OpenTofu (or replace `tofu` with `terraform`):

```sh
export TF_VAR_api_key=demo TF_VAR_admin_key=demo-admin
export TF_VAR_postgres_password=localtest12345
tofu -chdir=infrastructure/terraform init
tofu -chdir=infrastructure/terraform plan
tofu -chdir=infrastructure/terraform apply
```

These are public local-demo credentials. The console uses `demo-admin` by default; change its operator key if you supply another value. Stop the Compose stack first or supply different `TF_VAR_gateway_port` and `TF_VAR_dashboard_port` values. On OrbStack, set `DOCKER_CONTEXT=orbstack BUILDX_BUILDER=orbstack` in the environment so the image builder and provider use the same engine. The default endpoints are http://localhost:8787 and http://localhost:3180. `tofu -chdir=infrastructure/terraform destroy` removes this stack, including its ledger volume.
