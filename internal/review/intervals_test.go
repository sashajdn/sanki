package review

import (
	"strings"
	"testing"

	"github.com/alexjperkins/sanki/internal/anki"
)

func TestPreviewIntervals_NewCardUsesLearningSteps(t *testing.T) {
	newCard := anki.CardInfo{Type: anki.CardTypeNew}

	intervalPreview := PreviewIntervals(newCard)

	if intervalPreview.Again != "1m" && intervalPreview.Again != "<1m" {
		t.Errorf("Again for new card: got %q", intervalPreview.Again)
	}
	if intervalPreview.Good != "1.0d" {
		t.Errorf("Good for new card: got %q, want 1.0d", intervalPreview.Good)
	}
	if intervalPreview.Easy != "4.0d" {
		t.Errorf("Easy for new card: got %q, want 4.0d", intervalPreview.Easy)
	}
}

func TestPreviewIntervals_ReviewCardScalesByFactor(t *testing.T) {
	matureReviewCard := anki.CardInfo{
		Type:     anki.CardTypeReview,
		Interval: 10,
		Factor:   2500, // 2.5×
	}

	intervalPreview := PreviewIntervals(matureReviewCard)

	// Good: 10 * 2.5 = 25 days
	if !strings.HasPrefix(intervalPreview.Good, "25") {
		t.Errorf("Good: got %q, want ~25d", intervalPreview.Good)
	}
	// Easy: 10 * 2.5 * 1.3 = 32.5 → "33d"
	if !strings.HasPrefix(intervalPreview.Easy, "32") && !strings.HasPrefix(intervalPreview.Easy, "33") {
		t.Errorf("Easy: got %q, want ~33d", intervalPreview.Easy)
	}
	// Hard: 10 * 1.2 = 12 days
	if !strings.HasPrefix(intervalPreview.Hard, "12") {
		t.Errorf("Hard: got %q, want ~12d", intervalPreview.Hard)
	}
}

func TestPreviewIntervals_EnforcesMonotonicity(t *testing.T) {
	// Low factor: hard's 1.2× could exceed good's 1.3×, so we force hard < good.
	lowFactorReviewCard := anki.CardInfo{
		Type:     anki.CardTypeReview,
		Interval: 5,
		Factor:   1300, // 1.3× — very low
	}

	intervalPreview := PreviewIntervals(lowFactorReviewCard)

	// Hard should never equal or exceed Good.
	if intervalPreview.Hard == intervalPreview.Good {
		t.Errorf("Hard == Good (%q) violates monotonicity", intervalPreview.Hard)
	}
}

func TestPreviewIntervals_FormatScaling(t *testing.T) {
	// Long interval — should render in months/years.
	longTermReviewCard := anki.CardInfo{
		Type:     anki.CardTypeReview,
		Interval: 400, // 400 days
		Factor:   2500,
	}

	intervalPreview := PreviewIntervals(longTermReviewCard)

	// 400 * 2.5 = 1000 days ≈ 2.7y
	if !strings.HasSuffix(intervalPreview.Good, "y") {
		t.Errorf("Good for long interval: got %q, want year suffix", intervalPreview.Good)
	}
}

func TestFormatDuration_Units(t *testing.T) {
	testCases := []struct {
		inputDurationDays float64
		expectedOutput    string
	}{
		{0.0001, "<1m"},
		{1.0 / 1440.0, "1m"},      // 1 minute = 1/1440 of a day
		{10.0 / 1440.0, "10m"},    // 10 minutes
		{1.0 / 24.0, "1.0h"},      // 1 hour
		{1.5, "1.5d"},
		{15.0, "15d"},
		{61.0, "2.0mo"},
		{400.0, "1.1y"},
	}

	for _, singleCase := range testCases {
		t.Run(singleCase.expectedOutput, func(t *testing.T) {
			formatted := formatDuration(singleCase.inputDurationDays)
			if formatted != singleCase.expectedOutput {
				t.Errorf("formatDuration(%v): got %q, want %q",
					singleCase.inputDurationDays, formatted, singleCase.expectedOutput)
			}
		})
	}
}
