package main

import (
	"context"
	"github.com/jackc/pgx/v5"
)

func validSchedule(mask int) bool { return mask >= 1 && mask <= 127 }

// Dates are interpreted in Asia/Almaty, Monday is bit 0; Sunday bit 6.
// Query only historical versions rather than the latest schedule_mask column.
func scheduledOnDate(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, habitID, day string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT (
     COALESCE((SELECT schedule_mask FROM habit_schedule_versions
       WHERE habit_id=$1 AND effective_date<=$2::date ORDER BY effective_date DESC LIMIT 1),127)
       & (1 << (EXTRACT(ISODOW FROM $2::date)::int-1))
     ) <> 0`, habitID, day).Scan(&ok)
	return ok, err
}
