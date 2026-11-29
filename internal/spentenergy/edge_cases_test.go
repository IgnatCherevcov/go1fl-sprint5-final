package spentenergy

import (
	"testing"
	"time"
)

func TestMeanSpeedRejectsNegativeSteps(t *testing.T) {
	if got := MeanSpeed(-1, 1.75, time.Hour); got != 0 {
		t.Fatalf("MeanSpeed with negative steps = %v, want 0", got)
	}
}

func TestCaloriesRejectInvalidDuration(t *testing.T) {
	for _, duration := range []time.Duration{0, -time.Minute} {
		for name, calculate := range map[string]func(int, float64, float64, time.Duration) (float64, error){
			"walking": WalkingSpentCalories,
			"running": RunningSpentCalories,
		} {
			if calories, err := calculate(1000, 75, 1.75, duration); err == nil || calories != 0 {
				t.Errorf("%s with duration %v: calories = %v, error = %v", name, duration, calories, err)
			}
		}
	}
}
