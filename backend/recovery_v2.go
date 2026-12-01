package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Stored timestamps are absolute instants. All stages use the same Habiton
// business timezone, not the server's timezone (which differs in CI/Render).
func recoveryLocalDay(t time.Time) string {
	loc, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		loc = time.FixedZone("ALMT", 5*3600)
	}
	return t.In(loc).Format(time.DateOnly)
}

// Version 2 allows the micro-quest immediately. Step-up and return to full
// difficulty require a later *scheduled* day. The existing 48h deadline only
// applies before completion of the micro-quest.
func recoveryV2StageEligible(version int, action, today string, microAt, stepAt *time.Time, scheduled bool) (bool, string) {
	if version < 2 || action == "accept" || action == "micro" {
		return true, ""
	}
	var preceding *time.Time
	switch action {
	case "step":
		preceding = microAt
	case "original":
		preceding = stepAt
	default:
		return false, "Unknown recovery action"
	}
	if preceding == nil {
		return false, "Previous recovery stage has no completion date"
	}
	if today <= recoveryLocalDay(*preceding) {
		return false, "Your next step opens on a later scheduled habit day"
	}
	if !scheduled {
		return false, "This step is available only on a scheduled habit day"
	}
	return true, ""
}

func recoveryV2XP(action string, version int) int {
	if version < 2 {
		switch action {
		case "micro", "step":
			return 10
		case "original":
			return 20
		}
		return 0
	}
	// New plan max: 5 + 5 + 10 = 20 XP, no extra incentive to miss a day.
	switch action {
	case "micro", "step":
		return 5
	case "original":
		return 10
	}
	return 0
}

// We query historical schedule versions, so a user changing the schedule
// tomorrow doesn't retroactively change dates of existing recovery stages.
func recoveryNextScheduledDate(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, habitID, afterDay string) (string, error) {
	start, err := time.Parse(time.DateOnly, afterDay)
	if err != nil {
		return "", err
	}
	for i := 1; i <= 14; i++ {
		next := start.AddDate(0, 0, i).Format(time.DateOnly)
		planned, err := scheduledOnDate(ctx, q, habitID, next)
		if err != nil {
			return "", err
		}
		if planned {
			return next, nil
		}
	}
	return "", fmt.Errorf("no next scheduled day within 14 days")
}

func adaptiveRecoveryPlan(goal HabitGoal, category, reason, title, workload string, energy int) (RecoveryGoals, string, string, string) {
	plan, micro, step, name := recoveryPlan(goal, category, reason, title)
	lowCapacity := energy <= 2 || workload == "high" || reason == "fatigue"
	if !lowCapacity {
		return plan, micro, step, name
	}
	// Respect a user's explicitly written micro-quest. Never replace it.
	if goal.MicroQuest != "" {
		return plan, micro, step, name + "_low_capacity_custom"
	}
	if goal.Type == "minutes" && goal.Amount >= 5 {
		smaller := max(1, plan.Micro.Amount/2)
		plan.Micro = minuteGoal(smaller)
		// Maintain the monotonic micro < step < original progression.
		if plan.Step.Type == "minutes" && plan.Step.Amount <= smaller {
			plan.Step = minuteGoal(min(goal.Amount-1, smaller+1))
		}
		// Preserve title-aware prompts for cooking/walking/other custom habits.
		// Only generic timed templates are regenerated with new durations.
		if strings.EqualFold(category, "Other") || strings.Contains(name, "_cooking") || strings.Contains(name, "_walking") || strings.Contains(name, "_generic") {
			micro = fmt.Sprintf("%s (about %d minutes)", micro, smaller)
			step = fmt.Sprintf("%s (about %d minutes)", step, plan.Step.Amount)
		} else {
			micro, step, _ = formatTimedTemplate(category, reason, smaller, plan.Step.Amount)
		}
	} else if goal.Type == "repetitions" && goal.Amount >= 3 && plan.Micro.Type == "repetitions" {
		plan.Micro.Amount = max(1, plan.Micro.Amount/2)
	}
	return plan, micro, step, name + "_low_capacity"
}
