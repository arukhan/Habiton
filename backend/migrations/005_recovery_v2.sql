-- Stage 3: existing recovery plans remain on their original rules and XP awards.
-- Newly reported plans set rules_version=2. No historical data is rewritten.
ALTER TABLE recovery_sessions ADD COLUMN IF NOT EXISTS rules_version integer NOT NULL DEFAULT 1;
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid='recovery_sessions'::regclass AND conname='recovery_rules_version_valid') THEN
    ALTER TABLE recovery_sessions ADD CONSTRAINT recovery_rules_version_valid CHECK (rules_version IN (1,2));
  END IF;
END $$;
