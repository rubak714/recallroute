package study

import (
	"strings"
	"testing"
)

func TestAskNeed(t *testing.T) {
	for question, tier := range map[string]int{
		"Where does the Calvin cycle happen?":             1,
		"How many ATP does it need?":                      1,
		"Why does the plant need NADPH?":                  2,
		"What is the difference between the two phases?":  2,
		"Wie viele Moleküle braucht der Zyklus?":          1,
		"Warum braucht die Pflanze Licht?":                2,
		"Show me the capital":                             1, // "how" hides inside "show"
		"What " + strings.Repeat("very ", 25) + "is this": 2,
	} {
		if got := AskNeed(question); got.Tier != tier || got.Reason == "" {
			t.Errorf("%q: got tier %d (%s), want %d", question, got.Tier, got.Reason, tier)
		}
	}
}
