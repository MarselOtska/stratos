-- name: RecordUsage :exec
INSERT INTO usage_events (ledger,attempt_id,occurred_at,cost,event)
VALUES ($1,$2,$3,$4,$5);

-- name: UsageReport :many
SELECT to_char(occurred_at AT TIME ZONE 'UTC',sqlc.arg(pattern)::text)::text AS period,
       ledger,
       coalesce(event->>'Project','')::text AS project,
       coalesce(event->>'Credential','')::text AS credential,
       coalesce(event->>'Provider','')::text AS provider,
       coalesce(event->>'Model','')::text AS model,
       count(*) AS attempts,
       sum(cost)::bigint AS cost,
       coalesce(sum(cost) FILTER (WHERE event->>'Confirmed'='true'),0)::bigint AS confirmed_cost,
       coalesce(sum((event->>'Reserved')::bigint),0)::bigint AS reserved,
       coalesce(sum((event#>>'{Usage,prompt_tokens}')::bigint),0)::bigint AS input_tokens,
       coalesce(sum((event#>>'{Usage,completion_tokens}')::bigint),0)::bigint AS output_tokens,
       coalesce(sum((event#>>'{Usage,prompt_tokens_details,cached_tokens}')::bigint),0)::bigint AS cached_tokens
FROM usage_events
WHERE occurred_at >= sqlc.arg(start_at) AND occurred_at < sqlc.arg(end_at)
GROUP BY 1,2,3,4,5,6 ORDER BY 1 DESC,2,3,4,5,6;

-- name: ShadowPage :many
SELECT attempt_id, occurred_at, event
FROM usage_events
WHERE ledger = 'shadow'
  AND (occurred_at, attempt_id) < (sqlc.arg(before_at)::timestamptz, sqlc.arg(before_id)::text)
  AND (sqlc.arg(run)::text = '' OR event#>>'{Comparison,Run}' = sqlc.arg(run)::text)
  AND (sqlc.arg(direction)::text = '' OR
       (event#>>'{Comparison,Primary,Model}') || ' → ' || (event#>>'{Comparison,Shadow,Model}') = sqlc.arg(direction)::text)
ORDER BY occurred_at DESC, attempt_id DESC
LIMIT sqlc.arg(page_size);
