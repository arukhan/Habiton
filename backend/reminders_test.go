package main

import (
	"testing"
	"time"
)

func TestReminderTimeValidation(t *testing.T) {
	for _, tc := range []struct {
		value string
		valid bool
	}{
		{"09:00", true},
		{"20:30", true},
		{"00:00", true},
		{"23:59", true},
		{"24:00", false},
		{"12:60", false},
		{"9:00", false},
		{"hello", false},
	} {
		if validReminderTime(tc.value) != tc.valid {
			t.Errorf("validReminderTime(%q) unexpected", tc.value)
		}
	}
}

func TestReminderDue(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		t.Fatal(err)
	}

	target := time.Date(2026, 12, 5, 9, 0, 0, 0, loc)

	tests := []struct {
		name string
		now  time.Time
		want bool
	}{
		{"before reminder", target.Add(-time.Minute), false},
		{"exact reminder time", target, true},
		{"after 30 minutes", target.Add(30 * time.Minute), true},
		{"after 60 minutes", target.Add(time.Hour), true},
		{"after 2 hours", target.Add(2 * time.Hour), true},
		{"after 2 hours 59 minutes", target.Add(179 * time.Minute), true},
		{"after 3 hours", target.Add(3 * time.Hour), false},
		{"after 4 hours", target.Add(4 * time.Hour), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isReminderDue(tc.now, "09:00")
			if got != tc.want {
				t.Errorf("isReminderDue() = %v, want %v", got, tc.want)
			}
		})
	}

	if isReminderDue(target, "25:99") {
		t.Error("Invalid reminder time should not be due")
	}
}

func TestReminderContent(t *testing.T) {
	_, m := reminderContent("morning", 3, 3)
	if m == "" {
		t.Fatal("empty morning message")
	}

	_, m = reminderContent("evening", 3, 1)
	if m == "" {
		t.Fatal("empty evening message")
	}
}
