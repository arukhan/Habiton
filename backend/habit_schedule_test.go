package main

import "testing"

func TestScheduleMaskValidation(t *testing.T) {
	for _, mask := range []int{1, 5, 42, 127} {
		if !validSchedule(mask) {
			t.Fatalf("valid mask rejected: %d", mask)
		}
	}
	for _, mask := range []int{-1, 0, 128, 255} {
		if validSchedule(mask) {
			t.Fatalf("invalid mask accepted: %d", mask)
		}
	}
}
