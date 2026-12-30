CREATE TABLE IF NOT EXISTS usage_events (
  ledger text NOT NULL,
  attempt_id text NOT NULL,
  occurred_at timestamptz NOT NULL,
  cost bigint NOT NULL CHECK (cost >= 0),
  event jsonb NOT NULL,
  PRIMARY KEY (ledger, attempt_id)
);
CREATE INDEX IF NOT EXISTS usage_events_period ON usage_events (occurred_at);
-- An older installation can recover only its retained request window.
INSERT INTO usage_events (ledger,attempt_id,occurred_at,cost,event)
SELECT name,(item->>'ID') || '-' || (item->>'Attempt'),
       (item->>'At')::timestamptz,(item->>'Cost')::bigint,item
FROM accounts CROSS JOIN LATERAL jsonb_array_elements(state->'Events') AS item
WHERE item ?& ARRAY['ID','At','Attempt','Cost']
ON CONFLICT DO NOTHING;
