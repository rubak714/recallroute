package study

import (
	"strings"
	"unicode/utf8"
)

// Need says which tier a request should start at, and why. The reason is shown
// to the student, so the choice is never a secret.
type Need struct {
	Tier   int
	Reason string
}

// Words that ask for a connection between facts instead of one fact, in English
// and German.
var hardWords = map[string]bool{
	"why": true, "how": true, "compare": true, "explain": true, "difference": true, "differ": true,
	"warum": true, "wieso": true, "weshalb": true, "wie": true, "vergleiche": true,
	"erkläre": true, "unterschied": true, "unterschiede": true,
}

// "How many" and friends ask for one fact.
var lookups = []string{"how many", "how much", "how old", "how long", "how far", "how often",
	"wie viel", "wie viele", "wie oft", "wie lange", "wie heißt", "wie alt"}

func AskNeed(question string) Need {
	q := plain(question)
	for _, l := range lookups {
		if strings.HasPrefix(q, l+" ") {
			return Need{1, "asks for one fact"}
		}
	}
	words := strings.Fields(q)
	for _, w := range words {
		if hardWords[w] {
			return Need{2, `"` + w + `" asks for a connection`}
		}
	}
	if len(words) > 20 {
		return Need{2, "a long question"}
	}
	return Need{1, "asks for one fact"}
}

func CardsNeed(notes string) Need {
	if utf8.RuneCountInString(notes) > 1500 {
		return Need{2, "long notes"}
	}
	return Need{1, "short notes"}
}
