// Package study turns notes into prompts, and checks what comes back. A model
// may be wrong, so nothing it says is shown before it passed a check here.
package study

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rubak714/recallroute/backend/internal/llm"
)

const MaxNoteChars = 8000

type Card struct {
	Question string   `json:"question"`
	Answer   string   `json:"answer"`
	Wrong    []string `json:"wrong"`
	Quote    string   `json:"quote"`
}

type Answer struct {
	Found  bool   `json:"found"`
	Answer string `json:"answer"`
	Quote  string `json:"quote"`
}

const cardsSystem = `You write flashcards from a student's notes.
Use only the notes. Write in the language of the notes.
Each card has:
- quote: one sentence copied word for word from the notes
- question: one clear question that this sentence answers and that makes sense without the notes
- answer: a short answer, at most 12 words, using words from the quote
- wrong: exactly 3 short answers that are plausible but wrong`

const askSystem = `You answer a student's question using only their notes.
Write in the language of the question.
- quote: one sentence copied word for word from the notes that proves the answer, empty if there is none
- answer: one to three short sentences, empty if the notes do not contain the answer
- found: true if the quote answers the question, otherwise false
Never use knowledge that is not in the notes.`

// A model writes the fields in this order. The quote comes first, so that the
// answer is built on the proof and not the other way round. Go would sort the
// keys of a map, so the fields are plain JSON.
var (
	askShape = shape(`"quote": {"type": "string"}, "answer": {"type": "string"}, "found": {"type": "boolean"}`,
		"quote", "answer", "found")
	cardsShape = shape(`"cards": {"type": "array", "items": {"type": "object",
		"properties": {
			"quote": {"type": "string"}, "question": {"type": "string"}, "answer": {"type": "string"},
			"wrong": {"type": "array", "items": {"type": "string"}}},
		"required": ["quote", "question", "answer", "wrong"], "additionalProperties": false}}`,
		"cards")
)

func shape(properties string, required ...string) map[string]any {
	return map[string]any{
		"type": "object", "properties": json.RawMessage("{" + properties + "}"),
		"required": required, "additionalProperties": false,
	}
}

// CardCount is how many cards to ask for: about one for every 150 characters.
func CardCount(notes string) int {
	return min(max(utf8.RuneCountInString(notes)/150, 3), 8)
}

func CardsRequest(notes string) llm.Request {
	return llm.Request{
		Task:      "cards",
		System:    cardsSystem,
		Prompt:    fmt.Sprintf("Write %d flashcards from these notes.\n\nNOTES:\n%s", CardCount(notes), notes),
		Schema:    cardsShape,
		MaxTokens: 2000,
		Notes:     notes,
	}
}

func AskRequest(notes, question string) llm.Request {
	return llm.Request{
		Task:      "ask",
		System:    askSystem,
		Prompt:    "NOTES:\n" + notes + "\n\nQUESTION: " + question,
		Schema:    askShape,
		MaxTokens: 500,
		Notes:     notes,
		Question:  question,
	}
}

// ParseCards keeps the cards that pass every check. It returns an error when
// fewer than half of the requested cards are left.
func ParseCards(raw, notes string) ([]Card, error) {
	var out struct {
		Cards []Card `json:"cards"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, errors.New("not valid JSON")
	}
	var good []Card
	seen := map[string]bool{}
	problem := ""
	for _, c := range out.Cards {
		key := plain(c.Question)
		if err := checkCard(c, notes); err != nil {
			problem = err.Error()
		} else if !seen[key] {
			seen[key] = true
			good = append(good, c)
		}
	}
	want := CardCount(notes)
	if len(good)*2 < want {
		return nil, fmt.Errorf("only %d of %d cards passed: %s", len(good), want, problem)
	}
	return good[:min(len(good), want)], nil
}

func checkCard(c Card, notes string) error {
	answer := plain(c.Answer)
	switch {
	case plain(c.Question) == "" || answer == "":
		return errors.New("a question or an answer is empty")
	case !inNotes(c.Quote, notes):
		return errors.New("a quote is not in the notes")
	case !supported(c.Answer, c.Quote):
		return errors.New("an answer does not match its quote")
	case strings.Contains(" "+plain(c.Question)+" ", " "+answer+" "):
		return errors.New("a question gives its answer away")
	}
	options := map[string]bool{answer: true}
	for _, w := range c.Wrong {
		options[plain(w)] = true
	}
	if len(c.Wrong) != 3 || len(options) != 4 || options[""] {
		return errors.New("a card does not have three different wrong answers")
	}
	return nil
}

// ErrNotFound means the model looked and says that the notes have no answer.
var ErrNotFound = errors.New("says the notes do not contain the answer")

func ParseAnswer(raw, notes, question string) (Answer, error) {
	var a Answer
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return a, errors.New("not valid JSON")
	}
	switch {
	case !a.Found:
		return Answer{}, ErrNotFound
	case plain(a.Answer) == "":
		return a, errors.New("the answer is empty")
	case !inNotes(a.Quote, notes):
		return a, errors.New("the quote is not in the notes")
	}
	// What the answer adds to the question has to come from the quote.
	news := without(a.Answer, question)
	switch {
	case news == "":
		return a, errors.New("the answer only repeats the question")
	case !supported(news, a.Quote):
		return a, errors.New("the answer does not match its quote")
	}
	for _, n := range number.FindAllString(a.Answer, -1) {
		if !strings.Contains(notes, n) && !strings.Contains(question, n) {
			return a, fmt.Errorf("the number %s is not in the notes", n)
		}
	}
	return a, nil
}

var number = regexp.MustCompile(`\d+(?:[.,]\d+)*`)

// plain lowers the text and turns everything except letters and digits into
// single spaces, so that quotes match across line breaks and bullet points.
func plain(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// inNotes also accepts two sentences from different places, because a comparison
// often needs both. Each of them has to be real.
func inNotes(quote, notes string) bool {
	all := " " + plain(notes) + " "
	if utf8.RuneCountInString(plain(quote)) < 10 {
		return false
	}
	if strings.Contains(all, " "+plain(quote)+" ") {
		return true
	}
	for _, part := range sentenceEnd.Split(quote, -1) {
		if p := plain(part); p != "" && (utf8.RuneCountInString(p) < 10 || !strings.Contains(all, " "+p+" ")) {
			return false
		}
	}
	return true
}

var sentenceEnd = regexp.MustCompile(`[.!?…]+\s+|\n+`)

// without returns the words of answer that are not in the question.
func without(answer, question string) string {
	asked := " " + plain(question) + " "
	var out []string
	for _, w := range strings.Fields(plain(answer)) {
		if !strings.Contains(asked, " "+w+" ") {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// supported asks for at least half of the longer words of the answer to appear
// in the quote. Short words like "the" prove nothing, so they do not count.
func supported(answer, quote string) bool {
	q := " " + plain(quote) + " "
	words, hits := 0, 0
	for _, w := range strings.Fields(plain(answer)) {
		if utf8.RuneCountInString(w) < 4 && !number.MatchString(w) {
			continue
		}
		words++
		if strings.Contains(q, w) {
			hits++
		}
	}
	if words == 0 {
		return strings.Contains(q, " "+plain(answer)+" ")
	}
	return hits*2 >= words
}
