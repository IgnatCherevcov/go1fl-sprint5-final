package daysteps

import (
	"testing"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

func TestParsePreservesDayStepsOnError(t *testing.T) {
	initial := DaySteps{
		Steps: 1000, Duration: time.Hour,
		Personal: personaldata.Personal{Name: "Иван", Weight: 75, Height: 1.75},
	}
	for _, input := range []string{"2000,bad", "0,1h", "-1,1h", "2000,0m", "2000,-1h", " 2000,1h"} {
		walk := initial
		if err := walk.Parse(input); err == nil {
			t.Errorf("Parse(%q): expected error", input)
		}
		if walk != initial {
			t.Errorf("Parse(%q) modified data on error", input)
		}
	}
	walk := initial
	if err := walk.Parse("2000,30m"); err != nil {
		t.Fatal(err)
	}
	if walk.Personal != initial.Personal || walk.Steps != 2000 || walk.Duration != 30*time.Minute {
		t.Fatalf("unexpected parsed data: %+v", walk)
	}
}
