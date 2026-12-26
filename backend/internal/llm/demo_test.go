package llm_test

import (
	"context"
	"testing"

	"github.com/rubak714/recallroute/backend/internal/llm"
	"github.com/rubak714/recallroute/backend/internal/study"
)

const notes = `Rome began as a small settlement on the Tiber.
The Republic was governed by two consuls elected every year.
Hannibal crossed the Alps with elephants during the Second Punic War.
Augustus became the first emperor in 27 BC.`

// The demo provider has to pass the same checks as a real model.
func TestDemoPassesTheChecks(t *testing.T) {
	res, err := llm.Demo{}.Complete(context.Background(), "demo", study.CardsRequest(notes))
	if err != nil {
		t.Fatal(err)
	}
	cards, err := study.ParseCards(res.Text, notes)
	if err != nil || len(cards) < 3 {
		t.Fatalf("%d cards, %v", len(cards), err)
	}
	question := "Who crossed the Alps with elephants?"
	res, _ = llm.Demo{}.Complete(context.Background(), "demo", study.AskRequest(notes, question))
	if a, err := study.ParseAnswer(res.Text, notes, question); err != nil || a.Quote == "" {
		t.Fatalf("%+v, %v", a, err)
	}
}
