package main

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// fullStreakBefore counts consecutive ordinary/full check-ins immediately
// before a given local calendar day. It never changes historical logs.
// Recovery original-goal completions also write a kind='full' log.
func fullStreakBefore(ctx context.Context, tx pgx.Tx, habitID, day string) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
        WITH ranked AS (
            SELECT log_date,
                   row_number() OVER (ORDER BY log_date DESC) AS rn
            FROM habit_logs
            WHERE habit_id=$1 AND kind='full' AND log_date < $2::date
        )
        SELECT count(*)::int FROM ranked
        WHERE log_date = $2::date - rn::int
    `, habitID, day).Scan(&count)
	return count, err
}
