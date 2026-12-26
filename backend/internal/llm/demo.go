package llm

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// Demo is not a language model. It cuts sentences out of the notes with a few
// rules, so that the app can be tried without a key, a download or a network.
type Demo struct{}

var (
	sentenceEnd = regexp.MustCompile(`[.!?]\s+|\n+`)
	word        = regexp.MustCompile(`[\p{L}\d][\p{L}\d-]*`)
)

func (Demo) Complete(ctx context.Context, model string, req Request) (Response, error) {
	var reply any
	if req.Task == "cards" {
		reply = demoCards(req.Notes)
	} else {
		reply = demoAnswer(req.Notes, req.Question)
	}
	raw, err := json.Marshal(reply)
	return Response{Text: string(raw)}, err
}

func sentences(notes string) []string {
	var out []string
	for _, s := range sentenceEnd.Split(notes, -1) {
		s = strings.Trim(s, " \t-*#.")
		if len(word.FindAllString(s, -1)) >= 4 {
			out = append(out, s)
		}
	}
	return out
}

// demoCards hides the longest word of each sentence. The hidden words of the
// other sentences become the wrong answers.
func demoCards(notes string) any {
	type card struct {
		Question string   `json:"question"`
		Answer   string   `json:"answer"`
		Wrong    []string `json:"wrong"`
		Quote    string   `json:"quote"`
	}
	cards := []card{}
	var hidden []string
	for _, s := range sentences(notes) {
		longest := ""
		for _, w := range word.FindAllString(s, -1) {
			if len(w) > len(longest) && !slices.Contains(hidden, w) {
				longest = w
			}
		}
		if longest == "" || strings.Count(s, longest) != 1 {
			continue
		}
		hidden = append(hidden, longest)
		cards = append(cards, card{
			Question: "Fill the gap: " + strings.Replace(s, longest, "_____", 1),
			Answer:   longest, Quote: s,
		})
	}
	for i := range cards {
		for step := 1; step < len(hidden) && len(cards[i].Wrong) < 3; step++ {
			cards[i].Wrong = append(cards[i].Wrong, hidden[(i+step)%len(hidden)])
		}
	}
	return map[string]any{"cards": cards}
}

// demoAnswer returns the sentence that shares the most long words with the question.
func demoAnswer(notes, question string) any {
	best, bestHits := "", 0
	for _, s := range sentences(notes) {
		hits := 0
		for _, w := range word.FindAllString(strings.ToLower(question), -1) {
			if len(w) > 3 && strings.Contains(strings.ToLower(s), w) {
				hits++
			}
		}
		if hits > bestHits {
			best, bestHits = s, hits
		}
	}
	return map[string]any{"found": best != "", "answer": best, "quote": best}
}
