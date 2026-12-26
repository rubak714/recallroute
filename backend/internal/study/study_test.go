package study

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const notes = `Photosynthesis happens in the chloroplasts of plant cells.
- The light reactions take place in the thylakoid membrane
  and produce ATP and NADPH.
The Calvin cycle uses 3 molecules of CO2 to build one G3P.`

func card(change func(*Card)) Card {
	c := Card{
		Question: "Where do the light reactions take place?",
		Answer:   "In the thylakoid membrane",
		Wrong:    []string{"In the stroma", "In the nucleus", "In the cell wall"},
		Quote:    "The light reactions take place in the thylakoid membrane and produce ATP and NADPH.",
	}
	change(&c)
	return c
}

func TestCheckCard(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*Card)
		want   string // part of the error, empty means the card is fine
	}{
		"good card, quote runs over a line break": {func(c *Card) {}, ""},
		"invented quote":                    {func(c *Card) { c.Quote = "Light reactions happen at night in the roots." }, "not in the notes"},
		"quote too short to prove anything": {func(c *Card) { c.Quote = "the" }, "not in the notes"},
		"answer from somewhere else":        {func(c *Card) { c.Answer = "Mitochondrial matrix" }, "does not match its quote"},
		"question contains the answer":      {func(c *Card) { c.Question = "Is it in the thylakoid membrane?" }, "gives its answer away"},
		"two wrong answers":                 {func(c *Card) { c.Wrong = c.Wrong[:2] }, "three different"},
		"wrong answer equals the right one": {func(c *Card) { c.Wrong[0] = "in the Thylakoid membrane." }, "three different"},
		"empty question":                    {func(c *Card) { c.Question = " ? " }, "empty"},
	} {
		t.Run(name, func(t *testing.T) {
			err := checkCard(card(tc.change), notes)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestParseCardsKeepsGoodOnesAndDropsTheRest(t *testing.T) {
	good := card(func(*Card) {})
	other := card(func(c *Card) { c.Question = "Which membrane hosts the light reactions?" })
	bad := card(func(c *Card) { c.Quote = "This sentence was invented by the model." })
	raw, _ := json.Marshal(map[string]any{"cards": []Card{good, good, bad, other}})
	got, err := ParseCards(string(raw), notes)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %d cards, %v", len(got), err)
	}
}

func TestParseCardsRejectsTooFew(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{"cards": []Card{card(func(*Card) {})}})
	if _, err := ParseCards(string(raw), notes); err == nil || !strings.Contains(err.Error(), "only 1 of 3") {
		t.Fatalf("got %v", err)
	}
	if _, err := ParseCards("Sure! Here are your cards", notes); err == nil {
		t.Fatal("text that is not JSON passed")
	}
}

func TestParseAnswer(t *testing.T) {
	quote := `"quote":"The Calvin cycle uses 3 molecules of CO2 to build one G3P."`
	for name, tc := range map[string]struct{ raw, want string }{
		"good":            {`{"found":true,"answer":"It uses 3 molecules.",` + quote + `}`, ""},
		"invented number": {`{"found":true,"answer":"It uses 6 molecules.",` + quote + `}`, "number 6"},
		"two real sentences from different places": {`{"found":true,"answer":"They produce ATP in the chloroplasts.","quote":"The light reactions take place in the thylakoid membrane and produce ATP and NADPH. Photosynthesis happens in the chloroplasts of plant cells."}`, ""},
		"one real and one invented sentence":       {`{"found":true,"answer":"One makes ATP.","quote":"Photosynthesis happens in the chloroplasts of plant cells. It also happens in the roots at night."}`, "not in the notes"},
		"invented quote":                           {`{"found":true,"answer":"Three.","quote":"The cycle needs three of them."}`, "not in the notes"},
		"knowledge from elsewhere":                 {`{"found":true,"answer":"Marie Curie",` + quote + `}`, "does not match its quote"},
		"nothing new":                              {`{"found":true,"answer":"How many molecules",` + quote + `}`, "repeats the question"},
		"empty answer":                             {`{"found":true,"answer":"",` + quote + `}`, "empty"},
		"cut off":                                  {`{"found":true,"ans`, "JSON"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseAnswer(tc.raw, notes, "How many molecules?")
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
	if _, err := ParseAnswer(`{"found":false,"answer":"","quote":""}`, notes, "?"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestTheProofIsWrittenFirst(t *testing.T) {
	raw, _ := json.Marshal(AskRequest(notes, "?").Schema)
	if quote, found := strings.Index(string(raw), `"quote":`), strings.Index(string(raw), `"found":`); quote < 0 || quote > found {
		t.Fatalf("%s", raw)
	}
}
