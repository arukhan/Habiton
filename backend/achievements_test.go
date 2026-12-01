package main

import "testing"

func TestPerfectWeekOnlyWhenFullyCompleted(t *testing.T) {
	complete := []achievementDay{
		{"2026-11-23", 1, 1}, {"2026-11-24", 0, 0}, {"2026-11-25", 2, 2},
		{"2026-11-26", 0, 0}, {"2026-11-27", 1, 1}, {"2026-11-28", 0, 0},
		{"2026-11-29", 0, 0},
	}
	if !hasPerfectWeek(complete) {
		t.Fatal("expected a perfect scheduled week")
	}
	complete[2].completed = 1
	if hasPerfectWeek(complete) {
		t.Fatal("one missed habit must invalidate perfect week")
	}
	complete[2].completed = 2
	complete[0].total = 0
	complete[0].completed = 0
	complete[2].total = 0
	complete[2].completed = 0
	complete[4].total = 0
	complete[4].completed = 0
	if hasPerfectWeek(complete) {
		t.Fatal("empty week must not count")
	}
}
func TestProgressClamp(t *testing.T) {
	if clampProgress(-1, 10) != 0 || clampProgress(12, 10) != 10 || clampProgress(3, 10) != 3 {
		t.Fatal("progress outside bounds")
	}
}

func TestAchievementPersistencePostgres(t *testing.T) {
	ctx, db := integrationDB(t)
	userID := newID()
	if _, err := db.Exec(ctx, `INSERT INTO users(id,name,email,password_hash,xp)
        VALUES($1,'Badge Test','badge-test@example.test','unused',400)`, userID); err != nil {
		t.Fatal(err)
	}
	app := &App{DB: db}
	achieved, err := app.loadAchievements(ctx, userID, achievementStats{fullSessions: 10, bestStreak: 7, threeDays: true, perfectDays: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !achieved["first_step"].Unlocked || !achieved["unstoppable"].Unlocked || !achieved["level_up"].Unlocked {
		t.Fatalf("expected earned badges: %#v", achieved)
	}
	// Simulated current streak or history reset does not revoke an earned badge.
	again, err := app.loadAchievements(ctx, userID, achievementStats{})
	if err != nil {
		t.Fatal(err)
	}
	if !again["unstoppable"].Unlocked || again["unstoppable"].UnlockedAt == nil {
		t.Fatal("earned badge was revoked")
	}
	var rows int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM user_achievements WHERE user_id=$1`, userID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 6 {
		t.Fatalf("expected 6 distinct awards, got %d", rows)
	}
}
