package temporal

import (
	"fmt"
	"math"
	"strings"
)

// MaxExtractedLimit caps model output at a generous upper bound in the
// application's INR-like units while rejecting obviously malformed values.
const MaxExtractedLimit = 1_000_000_000.0

func ValidateCardEvent(event *CardEvent, expectedLastFour string) error {
	if event == nil {
		return fmt.Errorf("event is nil")
	}
	want := strings.TrimSpace(expectedLastFour)
	got := strings.TrimSpace(event.CardLastFour)
	if want == "" || got != want {
		return fmt.Errorf("event card last four %q does not match expected card", got)
	}
	for name, value := range map[string]*float64{
		"total_limit":     event.TotalLimit,
		"available_limit": event.AvailableLimit,
	} {
		if value == nil {
			continue
		}
		if math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 || *value > MaxExtractedLimit {
			return fmt.Errorf("%s is outside the accepted range", name)
		}
	}
	if event.TotalLimit != nil && event.AvailableLimit != nil && *event.AvailableLimit > *event.TotalLimit {
		return fmt.Errorf("available_limit exceeds total_limit")
	}
	return nil
}
