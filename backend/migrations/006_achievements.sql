-- Stage 4A: earned badges stay unlocked even if streak later resets.
-- Idempotent migration; no user, habit, XP, or recovery rows are modified.
CREATE TABLE IF NOT EXISTS user_achievements (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    achievement_id text NOT NULL CHECK (char_length(achievement_id) BETWEEN 1 AND 64),
    unlocked_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, achievement_id)
);
CREATE INDEX IF NOT EXISTS idx_user_achievements_user_date
    ON user_achievements (user_id, unlocked_at DESC);
