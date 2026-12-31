-- Serves newest-first pages of the shadow evaluation archive.
CREATE INDEX IF NOT EXISTS usage_events_shadow ON usage_events (occurred_at DESC, attempt_id DESC) WHERE ledger = 'shadow';
