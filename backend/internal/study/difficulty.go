package study

import "strings"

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

func AskNeed(notes, question string) Need {
	q := plain(question)
	if w := missingWord(notes, q); w != "" {
		return Need{2, `your notes do not mention "` + w + `"`}
	}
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

// missingWord returns the first longer word of the question that the notes do
// not use. Small models answer such questions from what they learned elsewhere,
// or make something up. Only the first five letters count, so that "publish"
// finds "published".
func missingWord(notes, question string) string {
	all := " " + plain(notes)
	for _, w := range strings.Fields(question) {
		letters := []rune(w)
		if len(letters) >= 5 && !questionWords[w] && !strings.Contains(all, " "+string(letters[:5])) {
			return w
		}
	}
	return ""
}

// Words that belong to asking, not to the topic.
var questionWords = map[string]bool{
	"where": true, "which": true, "whose": true, "there": true, "their": true, "about": true, "would": true,
	"could": true, "should": true, "called": true, "happen": true, "happens": true, "example": true, "notes": true,
	"explain": true, "compare": true, "difference": true, "between": true, "wurde": true, "wurden": true,
	"welche": true, "welcher": true, "welches": true, "warum": true, "heißt": true, "erkläre": true,
	"unterschied": true, "zwischen": true, "viele": true, "vielen": true, "beispiel": true,
}

// CardsNeed always asks for a large model. In the first measurement the small
// one wrote usable cards for one note out of six, and the wait was lost.
func CardsNeed() Need { return Need{2, "cards need a larger model"} }
