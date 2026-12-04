-- Stage 4C.2: per-user reminder settings and idempotent delivery journal.
-- Additive migration: existing subscriptions, achievements, XP and habit history stay intact.
CREATE TABLE IF NOT EXISTS notification_preferences (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    morning_enabled boolean NOT NULL DEFAULT false,
    evening_enabled boolean NOT NULL DEFAULT false,
    morning_time time NOT NULL DEFAULT '09:00',
    evening_time time NOT NULL DEFAULT '20:30',
    timezone text NOT NULL DEFAULT 'Asia/Almaty',
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS notification_deliveries (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint text NOT NULL,
    reminder_kind text NOT NULL CHECK (reminder_kind IN ('morning','evening')),
    local_date date NOT NULL,
    status text NOT NULL CHECK (status IN ('sending','accepted','failed')),
    attempted_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    UNIQUE (user_id, endpoint, reminder_kind, local_date)
);
CREATE INDEX IF NOT EXISTS idx_notification_deliveries_user ON notification_deliveries(user_id, attempted_at DESC);
