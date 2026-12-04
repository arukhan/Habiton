-- Stage 4C.1: Web Push device subscriptions. Safe to rerun on startup.
CREATE TABLE IF NOT EXISTS push_subscriptions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint text NOT NULL UNIQUE,
    p256dh text NOT NULL,
    auth_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_test_at timestamptz
);
CREATE INDEX IF NOT EXISTS idx_push_subscriptions_user ON push_subscriptions(user_id);
