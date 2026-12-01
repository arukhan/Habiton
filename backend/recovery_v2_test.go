package main

import (
	"testing"
	"time"
)

func TestRecoveryV2StageGate(t *testing.T) {
	earlier, err := time.Parse(time.RFC3339, "2026-11-30T18:00:00+05:00")
	if err != nil {
		t.Fatal(err)
	}
	same, _ := time.Parse(time.RFC3339, "2026-12-01T06:00:00+05:00")
	testCases := []struct {
		name            string
		version         int
		action, today   string
		micro, step     *time.Time
		scheduled, want bool
	}{
		{"micro immediately", 2, "micro", "2026-12-01", nil, nil, false, true},
		{"step same day", 2, "step", "2026-12-01", &same, nil, true, false},
		{"step non-scheduled", 2, "step", "2026-12-01", &earlier, nil, false, false},
		{"step tomorrow", 2, "step", "2026-12-01", &earlier, nil, true, true},
		{"original same day", 2, "original", "2026-12-01", nil, &same, true, false},
		{"original later planned day", 2, "original", "2026-12-01", nil, &earlier, true, true},
		{"legacy same day", 1, "original", "2026-12-01", nil, &same, false, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := recoveryV2StageEligible(tc.version, tc.action, tc.today, tc.micro, tc.step, tc.scheduled)
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRecoveryXPVersioned(t *testing.T) {
	if recoveryV2XP("micro", 2)+recoveryV2XP("step", 2)+recoveryV2XP("original", 2) != 20 {
		t.Fatal("new recovery should award max 20 XP")
	}
	if recoveryV2XP("micro", 1)+recoveryV2XP("step", 1)+recoveryV2XP("original", 1) != 40 {
		t.Fatal("legacy recovery XP was changed")
	}
}

func TestAdaptiveRecoveryLowCapacity(t *testing.T) {
	goal := minuteGoal(30)
	high, _, _, _ := adaptiveRecoveryPlan(goal, "Reading", "exams", "Read", "low", 5)
	low, _, _, _ := adaptiveRecoveryPlan(goal, "Reading", "fatigue", "Read", "high", 1)
	if low.Micro.Amount >= high.Micro.Amount || low.Micro.Amount < 1 {
		t.Fatalf("unexpected adapted micro: %d, regular: %d", low.Micro.Amount, high.Micro.Amount)
	}
	if low.Step.Amount <= low.Micro.Amount || low.Step.Amount >= 30 {
		t.Fatalf("invalid adapted step: %d", low.Step.Amount)
	}
	custom := minuteGoal(30)
	custom.MicroQuest = "Read one paragraph."
	plan, text, _, _ := adaptiveRecoveryPlan(custom, "Reading", "fatigue", "Read", "high", 1)
	if plan.Micro.Type != "action" || text != custom.MicroQuest {
		t.Fatal("custom micro-quest changed")
	}
}
