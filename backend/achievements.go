package main

import (
	"context"
	"fmt"
	"time"
)

// A milestone is computed from the user's actual history and stored forever
// after it has first been earned. No milestone grants XP.
type achievementStats struct {
	fullSessions int
	microQuests  int
	bestStreak   int
	threeDays    bool
	perfectDays  int
	perfectWeek  bool
}

type achievementDay struct {
	date      string
	total     int
	completed int
}

type achievementProgress struct {
	Current    int        `json:"current"`
	Target     int        `json:"target"`
	Unlocked   bool       `json:"unlocked"`
	UnlockedAt *time.Time `json:"unlocked_at"`
}

// A perfect week is a completed Monday-Sunday calendar week. A day without
// scheduled habits does not count against the user; the week must contain
// at least one scheduled task. The input contains the recent 14 daily bars.
func hasPerfectWeek(days []achievementDay) bool {
	for end := 6; end < len(days); end++ {
		sunday, err := time.Parse(time.DateOnly, days[end].date)
		if err != nil || sunday.Weekday() != time.Sunday {
			continue
		}
		hasTasks, complete, consecutive := false, true, true
		for i := end - 6; i <= end; i++ {
			date, err := time.Parse(time.DateOnly, days[i].date)
			if err != nil || !date.Equal(sunday.AddDate(0, 0, i-end)) {
				consecutive = false
				break
			}
			if days[i].total > 0 {
				hasTasks = true
			}
			if days[i].completed < days[i].total {
				complete = false
			}
		}
		if consecutive && complete && hasTasks {
			return true
		}
	}
	return false
}

func clampProgress(current, target int) int {
	if current < 0 {
		return 0
	}
	if current > target {
		return target
	}
	return current
}

var achievementOrder = []string{
	"first_step", "three_days", "unstoppable", "habit_master",
	"small_steps", "century_club", "perfect_day", "perfect_week",
	"comeback", "rising_again", "resilient_hero", "level_up",
}

func (a *App) loadAchievements(ctx context.Context, userID string, s achievementStats) (map[string]achievementProgress, error) {
	var completedRecoveries, xp int
	if err := a.DB.QueryRow(ctx, `SELECT COUNT(*) FROM recovery_sessions WHERE user_id=$1 AND status='completed'`, userID).Scan(&completedRecoveries); err != nil {
		return nil, err
	}
	if err := a.DB.QueryRow(ctx, `SELECT xp FROM users WHERE id=$1`, userID).Scan(&xp); err != nil {
		return nil, err
	}
	level := 1 + xp/100

	streak3 := 0
	if s.threeDays || s.bestStreak >= 3 {
		streak3 = 3
	}
	values := map[string][2]int{
		"first_step": {s.fullSessions, 1}, "three_days": {streak3, 3},
		"unstoppable": {s.bestStreak, 7}, "habit_master": {s.bestStreak, 30},
		"small_steps": {s.fullSessions, 10}, "century_club": {s.fullSessions, 100},
		"perfect_day": {s.perfectDays, 1}, "perfect_week": {boolNumber(s.perfectWeek), 1},
		"comeback": {s.microQuests, 1}, "rising_again": {completedRecoveries, 1},
		"resilient_hero": {completedRecoveries, 5}, "level_up": {level, 5},
	}
	for _, id := range achievementOrder {
		v := values[id]
		if v[0] < v[1] {
			continue
		}
		if _, err := a.DB.Exec(ctx, `INSERT INTO user_achievements(user_id,achievement_id)
            VALUES($1,$2) ON CONFLICT (user_id,achievement_id) DO NOTHING`, userID, id); err != nil {
			return nil, fmt.Errorf("persist achievement %s: %w", id, err)
		}
	}
	rows, err := a.DB.Query(ctx, `SELECT achievement_id,unlocked_at FROM user_achievements WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	unlocked := make(map[string]time.Time)
	for rows.Next() {
		var id string
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			rows.Close()
			return nil, err
		}
		unlocked[id] = at
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	result := make(map[string]achievementProgress, len(values))
	for _, id := range achievementOrder {
		v := values[id]
		p := achievementProgress{Current: clampProgress(v[0], v[1]), Target: v[1]}
		if at, ok := unlocked[id]; ok {
			p.Unlocked = true
			p.UnlockedAt = &at
			p.Current = p.Target
		}
		result[id] = p
	}
	return result, nil
}
func boolNumber(value bool) int {
	if value {
		return 1
	}
	return 0
}
