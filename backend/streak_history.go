package main

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Counts preceding scheduled days with full check-ins, walking backwards
// from the latest scheduled day before the requested date. Unscheduled days
// never break a streak. This is read-only and preserves all old logs.
func fullStreakBefore(ctx context.Context, tx pgx.Tx, habitID, day string) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
    WITH scheduled_days AS (
      SELECT d.scheduled_date::date AS scheduled_date,
       row_number() OVER (ORDER BY d.scheduled_date DESC) rn
      FROM generate_series(($2::date-3650)::timestamp,($2::date-1)::timestamp,interval '1 day') AS d(scheduled_date)
      WHERE d.scheduled_date::date >= (SELECT LEAST((created_at AT TIME ZONE 'Asia/Almaty')::date,
                COALESCE((SELECT MIN(log_date) FROM habit_logs WHERE habit_id=$1),
                (created_at AT TIME ZONE 'Asia/Almaty')::date)) FROM habits WHERE id=$1)
        AND (COALESCE((SELECT v.schedule_mask FROM habit_schedule_versions v WHERE v.habit_id=$1
                     AND v.effective_date<=d.scheduled_date::date ORDER BY v.effective_date DESC LIMIT 1),127)
             & (1 << (EXTRACT(ISODOW FROM d.scheduled_date)::int-1)))<>0
    ), marks AS (
      SELECT s.rn, s.scheduled_date, EXISTS (SELECT 1 FROM habit_logs l WHERE l.habit_id=$1 AND l.kind='full' AND l.log_date=s.scheduled_date) completed
      FROM scheduled_days s
    )
    SELECT COUNT(*)::int FROM marks m
    WHERE m.completed AND NOT EXISTS (SELECT 1 FROM marks earlier WHERE earlier.rn<m.rn AND NOT earlier.completed)
  `, habitID, day).Scan(&count)
	return count, err
}
