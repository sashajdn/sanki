package review

import (
	"fmt"
	"math"

	"github.com/alexjperkins/sanki/internal/anki"
)

// IntervalPreview is the human-readable forecast for each ease button.
// Keys are the ease buttons Anki uses: "again" (1), "hard" (2),
// "good" (3), "easy" (4).
type IntervalPreview struct {
	Again string `json:"again"`
	Hard  string `json:"hard"`
	Good  string `json:"good"`
	Easy  string `json:"easy"`
}

// AsMap renders the preview as the ease-button-indexed map the CLI emits.
func (intervalPreview IntervalPreview) AsMap() map[string]string {
	return map[string]string{
		"1": intervalPreview.Again,
		"2": intervalPreview.Hard,
		"3": intervalPreview.Good,
		"4": intervalPreview.Easy,
	}
}

// Anki's default scheduler constants. We intentionally use Anki's defaults
// rather than reading per-deck config: AnkiConnect doesn't expose deck
// configs cleanly, and the user knows these are estimates (see the CLI
// help text). They match what most decks ship with.
const (
	defaultGraduatingIntervalDays   = 1
	defaultEasyIntervalDays         = 4
	defaultHardIntervalMultiplier   = 1.2
	defaultEasyBonusMultiplier      = 1.3
	defaultIntervalModifier         = 1.0
	defaultStartingEaseFactorMilli  = 2500 // 250%
	defaultRelearningIntervalDays   = 1
	defaultAgainLearningStepSeconds = 60   // 1 minute
	defaultLearningStepGoodSeconds  = 600  // 10 minutes
)

// PreviewIntervals estimates how Anki will reschedule a card for each ease
// button. The result is a best-effort approximation of Anki's SM2-like
// scheduler using its default per-deck configuration. It does NOT read the
// card's actual deck config — for that we'd need a `getDeckConfig` call we
// haven't wired yet — so callers should present the result as estimates.
func PreviewIntervals(reviewCard anki.CardInfo) IntervalPreview {
	switch reviewCard.Type {
	case anki.CardTypeNew, anki.CardTypeLearning:
		return previewLearningIntervals(reviewCard)
	case anki.CardTypeRelearning:
		return previewRelearningIntervals(reviewCard)
	case anki.CardTypeReview:
		return previewReviewIntervals(reviewCard)
	default:
		return previewReviewIntervals(reviewCard)
	}
}

// previewLearningIntervals handles cards that are still in the initial
// learning phase (type 0/1). The exact step structure depends on deck
// config; we use Anki's stock defaults: [1m, 10m], graduating to 1d.
func previewLearningIntervals(_ anki.CardInfo) IntervalPreview {
	return IntervalPreview{
		Again: formatDuration(float64(defaultAgainLearningStepSeconds) / 86400.0),
		Hard:  formatDuration(float64(defaultLearningStepGoodSeconds) / 86400.0),
		Good:  formatDuration(float64(defaultGraduatingIntervalDays)),
		Easy:  formatDuration(float64(defaultEasyIntervalDays)),
	}
}

// previewRelearningIntervals handles cards that lapsed and are being
// re-learned (type 3). After a single relearn step, default is 1 day.
func previewRelearningIntervals(_ anki.CardInfo) IntervalPreview {
	return IntervalPreview{
		Again: formatDuration(float64(defaultAgainLearningStepSeconds) / 86400.0),
		Hard:  formatDuration(float64(defaultLearningStepGoodSeconds) / 86400.0),
		Good:  formatDuration(float64(defaultRelearningIntervalDays)),
		Easy:  formatDuration(float64(defaultRelearningIntervalDays + 1)),
	}
}

// previewReviewIntervals computes intervals for mature/young review cards
// (type 2). This is the case where Anki's SM2-style scheduler applies:
//
//	again → relearning (≈ 10 min, then 1 day)
//	hard  → currentInterval × 1.2 × intervalModifier
//	good  → currentInterval × (factor/1000) × intervalModifier
//	easy  → currentInterval × (factor/1000) × easyBonus × intervalModifier
func previewReviewIntervals(reviewCard anki.CardInfo) IntervalPreview {
	easeFactorMultiplier := float64(reviewCard.Factor) / 1000.0
	if easeFactorMultiplier <= 0 {
		easeFactorMultiplier = float64(defaultStartingEaseFactorMilli) / 1000.0
	}

	currentIntervalDays := float64(reviewCard.Interval)
	if currentIntervalDays < 1 {
		currentIntervalDays = 1
	}

	hardIntervalDays := currentIntervalDays * defaultHardIntervalMultiplier * defaultIntervalModifier
	goodIntervalDays := currentIntervalDays * easeFactorMultiplier * defaultIntervalModifier
	easyIntervalDays := currentIntervalDays * easeFactorMultiplier * defaultEasyBonusMultiplier * defaultIntervalModifier

	// Anki enforces strict monotonicity: hard < good < easy. When the
	// factor is low, hard's multiplier (1.2) can exceed good's factor.
	if hardIntervalDays >= goodIntervalDays {
		hardIntervalDays = goodIntervalDays - 1
		if hardIntervalDays < 1 {
			hardIntervalDays = 1
		}
	}
	if easyIntervalDays <= goodIntervalDays {
		easyIntervalDays = goodIntervalDays + 1
	}

	return IntervalPreview{
		Again: formatDuration(float64(defaultLearningStepGoodSeconds) / 86400.0),
		Hard:  formatDuration(hardIntervalDays),
		Good:  formatDuration(goodIntervalDays),
		Easy:  formatDuration(easyIntervalDays),
	}
}

// formatDuration turns a duration in days into Anki's mixed-unit string
// representation: "<1m", "10m", "1.2d", "3.4mo", "2.1y".
func formatDuration(durationDays float64) string {
	if durationDays <= 0 {
		return "<1m"
	}

	durationSeconds := durationDays * 86400.0
	if durationSeconds < 60 {
		return "<1m"
	}
	if durationSeconds < 3600 {
		minutes := int(math.Round(durationSeconds / 60.0))
		return fmt.Sprintf("%dm", minutes)
	}
	if durationDays < 1 {
		hours := durationSeconds / 3600.0
		return fmt.Sprintf("%.1fh", hours)
	}
	if durationDays < 60 {
		if durationDays < 10 {
			return fmt.Sprintf("%.1fd", durationDays)
		}
		return fmt.Sprintf("%dd", int(math.Round(durationDays)))
	}
	if durationDays < 365 {
		months := durationDays / 30.0
		return fmt.Sprintf("%.1fmo", months)
	}
	years := durationDays / 365.0
	return fmt.Sprintf("%.1fy", years)
}
