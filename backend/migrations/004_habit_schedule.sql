-- Stage 2: keep all historic habits daily unless user explicitly changes schedule.
-- Monday=bit 0 ... Sunday=bit 6; 127 means every day.
ALTER TABLE habits ADD COLUMN IF NOT EXISTS schedule_mask integer NOT NULL DEFAULT 127;
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint
                 WHERE conrelid='habits'::regclass AND conname='habits_schedule_mask_valid') THEN
    ALTER TABLE habits ADD CONSTRAINT habits_schedule_mask_valid CHECK (schedule_mask BETWEEN 1 AND 127);
  END IF;
END $$;
CREATE TABLE IF NOT EXISTS habit_schedule_versions (
  habit_id uuid NOT NULL REFERENCES habits(id) ON DELETE CASCADE,
  effective_date date NOT NULL,
  schedule_mask integer NOT NULL CHECK (schedule_mask BETWEEN 1 AND 127),
  PRIMARY KEY(habit_id,effective_date)
);
CREATE INDEX IF NOT EXISTS idx_habit_schedule_date ON habit_schedule_versions(habit_id,effective_date DESC);
-- Existing users retain daily history; no old check-in is rewritten.
INSERT INTO habit_schedule_versions (habit_id,effective_date,schedule_mask)
SELECT h.id, LEAST((h.created_at AT TIME ZONE 'Asia/Almaty')::date,
  COALESCE((SELECT MIN(l.log_date) FROM habit_logs l WHERE l.habit_id=h.id),
           (h.created_at AT TIME ZONE 'Asia/Almaty')::date)),127
FROM habits h
WHERE TRUE
ON CONFLICT (habit_id,effective_date) DO NOTHING;
