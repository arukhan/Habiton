package main

import (
	"testing"
	"time"
)

func TestReminderTimeValidation(t *testing.T) {
	for _, tc := range []struct {
		value string
		valid bool
	}{{"09:00", true}, {"20:30", true}, {"00:00", true}, {"23:59", true}, {"24:00", false}, {"12:60", false}, {"9:00", false}, {"hello", false}} {
		if validReminderTime(tc.value) != tc.valid {
			t.Errorf("validReminderTime(%q) unexpected", tc.value)
		}
	}
}
func TestReminderDue(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Almaty")
	now := time.Date(2026, 12, 4, 9, 30, 0, 0, loc)
	if !isReminderDue(now, "09:00") || isReminderDue(now, "10:00") || isReminderDue(now, "08:00") {
		t.Fatal("invalid due window")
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
