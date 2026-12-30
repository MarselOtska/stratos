# Design decisions

## Boundaries and compatibility

One deployment represents one tenant and one default project. API and admin keys grant inference and operator access respectively. A shared database means a shared ledger. There is no tenant selector. Use separate deployments and databases for isolation. Operator endpoints and Prometheus require the admin key. The console sends demo-admin until a tab-specific key is supplied. For deployment, replace both keys using a secret manager, restrict ingress, terminate TLS, remove demo defaults, add identity-based authorization and audit administrative writes. Never put paid keys in the browser.

The chat subset accepts plain user, system and assistant text. Unknown fields fail closed. Max output defaults to 256, capped at 8192. Single-choice JSON and content-delta SSE are supported. Select json_object for JSON mode. No images, logprobs, multi-turn tool results, streaming tools, SDK parity or schema guarantees. A final streaming error replaces DONE on provider interruption. Tool definitions are forwarded for eligible non-stream models only. No tool executor exists.

The two in-process deterministic providers always start enabled. Atlas delays 24 ms and Cirrus 9 ms. To target Ollama set OLLAMA_URL and OLLAMA_MODEL and request that model explicitly. Arbitrary network endpoints are outside the local trust boundary. OpenAI and Anthropic use their OpenAI-compatible endpoints via OPENAI_API_KEY and ANTHROPIC_API_KEY. Both require non-demo gateway credentials. Model names, rates and capabilities are examples. Validate against your account before enabling. Configured network models can enter automatic routing, including fallback. A zero-cost Ollama entry excludes hardware and power. The mock models can answer auto requests even with cloud keys configured. Keep the demo separate from applications.

## Selection

Before scoring, intersect the explicit model, privacy header, policy allowlist, local flag, format and tool requirements, context bound, latency ceiling, circuit and available ledger balance. An empty allowlist permits all registered providers. Positive latency ceilings reject unmeasured candidates. Policy weights must sum to one. The default score is

    .40 quality + .25 latencyUtility + .25 costUtility + .10 reliability

Latency utility is 500/(500+EWMA milliseconds), cost utility is 10000/(10000+reserved microdollars). Reliability is an EWMA of successes with alpha 0.2. Latency starts at the first observation. Unknown utilities start at zero. Quality is a static demo prior, not an evaluation result. Priority and capability modes use registration order after eligibility. Weighted sampling sorts independent U^(1/weight) keys. All initial weights are one. Policy changes and measurements are process-local. GET and PUT /api/v1/policy exchange the whole policy object.

Each target has 32 non-queued slots. One half-open probe is admitted after cooldown. The gateway considers the top two candidates, at most once each. Fallback follows transport errors, 429, 5xx or injected retryable errors, with exponential delay plus jitter and Retry-After bounded by the outer deadline. No fallback after emitting content or for requests with tools. Explicit model pinning limits alternatives. The fixed minute rate limit applies per process. Health is passive. A previous in-flight completion can affect a circuit after another call trips it.

## Accounting and shadows

Limits are lifetime microdollars per primary or shadow ledger. For each attempt, reserve (normalized JSON bytes + 128) × input rate + max_tokens × output rate. This conservative heuristic is not a provider tokenizer. Atlas uses 2/6 and Cirrus 1/2 microdollars per input/output token. Network rates are illustrative. No cache discount. Confirmed token counts within the reservation envelope settle at the configured rates. Unconfirmed or out-of-envelope network usage consumes the whole hold. Mock interruptions charge emitted output. External bills can differ. This is an internal admission cap, not invoice reconciliation.

The in-memory implementation uses a mutex. PostgreSQL uses a transaction and SELECT FOR UPDATE on a JSONB account row. The settlement removes the outstanding request-attempt ID, releases unused funds and writes metadata atomically. Duplicate settlement is a no-op. New client submissions receive fresh IDs. A crash can strand holds. Reconcile them against provider records before releasing funds. Spend survives expiry of detail. Only the last 500 attempts remain per ledger. The coarse row lock, JSON rewrites even on reads and local mutex favor inspectability over throughput. Replace with append-only partitioned events, indexed dimensions, immutable versioned prices and idempotent reconciliation before scaling. Usage and costs currently return ledger totals. No period rollups.

X-Shadow: true requests sampling after primary success. Four background slots, an independent timeout and a separate ledger bound work. Saturation skips samples. Only the alternative in-process mock can receive a shadow. All message content becomes [redacted]. Tool-bearing requests are skipped. This is a structure and operational comparison only. Redaction precludes comparing answer meaning. JSON validity checks syntax, not adherence to a schema. The offline fixture suite separately checks exact labels, numeric tolerance, expected fields, keywords and forbidden phrases. Tool selection is assessed as a textual choice. Keyword matches can accept incorrect answers. The Wilson interval describes binary outcomes under independent sampling assumptions. These synthetic tasks do not estimate general model quality.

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

Use docker compose -f docker-compose.yml -f infrastructure/observe.yml up --build for the optional telemetry overlay. Set Grafana's default Prometheus source to http://prometheus:9090 and import infrastructure/grafana.json. Jaeger UI uses localhost port 16686. The overlay configuration was syntax checked only. Only gateway, primary/shadow and provider spans are implemented. Metrics expose attempt and error counts, EWMA, circuit, spend and active shadows. Add histograms, authentication spans, retry and dropped-work counters, storage alerts, distributed rate limits and admission fairness before a shared rollout.
