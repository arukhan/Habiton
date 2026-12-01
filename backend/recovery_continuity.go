package main

import (
	"context"
	"github.com/jackc/pgx/v5"
)

// Use this for the displayed current streak, NOT for Recovery eligibility.
// Completion of a recovery bridges the missed scheduled day. Its micro and
// step-up check-ins also count as engagement on scheduled days; regular full
// days continue to count normally. Existing history is never edited.
func habitContinuityBefore(ctx context.Context, tx pgx.Tx, habitID, day string) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
      WITH scheduled_days AS (
        SELECT dates.scheduled_date::date AS scheduled_date,
               row_number() OVER (ORDER BY dates.scheduled_date DESC) AS rn
        FROM generate_series(($2::date-3650)::timestamp, ($2::date-1)::timestamp, interval '1 day') AS dates(scheduled_date)
        WHERE dates.scheduled_date::date >= (
          SELECT LEAST((h.created_at AT TIME ZONE 'Asia/Almaty')::date,
            COALESCE((SELECT min(l.log_date) FROM habit_logs l WHERE l.habit_id=$1),
              (h.created_at AT TIME ZONE 'Asia/Almaty')::date))
          FROM habits h WHERE h.id=$1
        ) AND (
          COALESCE((SELECT v.schedule_mask FROM habit_schedule_versions v
                    WHERE v.habit_id=$1 AND v.effective_date<=dates.scheduled_date::date
                    ORDER BY v.effective_date DESC LIMIT 1),127)
          & (1 << (EXTRACT(ISODOW FROM dates.scheduled_date)::int-1))
        ) <> 0
      ), marks AS (
        SELECT s.rn, (
          EXISTS (SELECT 1 FROM habit_logs l WHERE l.habit_id=$1
                  AND l.log_date=s.scheduled_date AND l.kind IN ('full','recovery','step_up'))
          OR EXISTS (SELECT 1 FROM recovery_sessions r WHERE r.habit_id=$1
                  AND r.missed_date=s.scheduled_date AND r.status='completed')
        ) AS engaged FROM scheduled_days s
      )
      SELECT count(*)::int FROM marks m WHERE m.engaged
        AND NOT EXISTS (SELECT 1 FROM marks nearer
                        WHERE nearer.rn<m.rn AND NOT nearer.engaged)
    `, habitID, day).Scan(&count)
	return count, err
}
