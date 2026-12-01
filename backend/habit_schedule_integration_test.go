package main

import (
	"testing"
	"time"
)

func TestHabitScheduleVersionsPostgres(t *testing.T) {
	ctx, db := integrationDB(t)
	id, user := newID(), newID()
	if _, err := db.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES ($1,'Schedule','schedule@example.test','x')`, user); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO habits(id,user_id,title,target_minutes,schedule_mask) VALUES($1,$2,'Reading',30,5)`, id, user); err != nil {
		t.Fatal(err)
	}
	today := localDate()
	now, err := time.Parse("2006-01-02", today)
	if err != nil {
		t.Fatal(err)
	}
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
	// Legacy schedule is all days; planned change is first applied tomorrow.
	if _, err := db.Exec(ctx, `INSERT INTO habit_schedule_versions(habit_id,effective_date,schedule_mask)
 VALUES($1,$2::date,127),($1,$3::date,5)`, id, yesterday, tomorrow); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for _, tc := range []struct {
		date string
		want bool
	}{
		{yesterday, true}, {today, true},
		{tomorrow, ((5 >> ((int(now.AddDate(0, 0, 1).Weekday()) + 6) % 7)) & 1) == 1},
	} {
		got, err := scheduledOnDate(ctx, tx, id, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Errorf("%s scheduled=%v, want %v", tc.date, got, tc.want)
		}
	}
}
