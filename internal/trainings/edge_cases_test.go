package trainings

import (
	"testing"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

func TestParsePreservesTrainingOnError(t *testing.T) {
	initial := Training{
		Steps: 1000, TrainingType: "Бег", Duration: time.Hour,
		Personal: personaldata.Personal{Name: "Иван", Weight: 75, Height: 1.75},
	}
	for _, input := range []string{
		"2000,Ходьба,bad", "0,Бег,1h", "-1,Бег,1h", "2000,Бег,0m", "2000,Бег,-1h", " 2000,Бег,1h",
	} {
		training := initial
		if err := training.Parse(input); err == nil {
			t.Errorf("Parse(%q): expected error", input)
		}
		if training != initial {
			t.Errorf("Parse(%q) modified data on error", input)
		}
	}
	training := initial
	if err := training.Parse("2000,Ходьба,30m"); err != nil {
		t.Fatal(err)
	}
	if training.Personal != initial.Personal || training.Steps != 2000 || training.Duration != 30*time.Minute || training.TrainingType != "Ходьба" {
		t.Fatalf("unexpected parsed data: %+v", training)
	}
}

func TestActionInfoRejectsInvalidTraining(t *testing.T) {
	training := Training{
		Steps: 1000, TrainingType: "Бег", Duration: time.Hour,
		Personal: personaldata.Personal{Weight: 75, Height: 1.75},
	}
	for _, invalid := range []Training{
		{Steps: -1, TrainingType: "Бег", Duration: time.Hour, Personal: training.Personal},
		{Steps: 1000, TrainingType: "Бег", Duration: 0, Personal: training.Personal},
		{Steps: 1000, TrainingType: "Ходьба", Duration: time.Hour},
	} {
		if text, err := invalid.ActionInfo(); err == nil || text != "" {
			t.Errorf("invalid training: text = %q, error = %v", text, err)
		}
	}
	training.TrainingType = "Велосипед"
	if text, err := training.ActionInfo(); text != "" || err == nil || err.Error() != "неизвестный тип тренировки" {
		t.Fatalf("unknown type: text = %q, error = %v", text, err)
	}
}
