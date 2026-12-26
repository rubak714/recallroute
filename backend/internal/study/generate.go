package study

import (
	"context"
	"errors"

	"github.com/rubak714/recallroute/backend/internal/router"
)

// Receipt tells the student which models worked on a request, and why.
type Receipt struct {
	Need     int              `json:"need"`
	Reason   string           `json:"reason"`
	Attempts []router.Attempt `json:"attempts"`
}

func MakeCards(ctx context.Context, r *router.Router, notes string) ([]Card, Receipt, error) {
	need := CardsNeed()
	var cards []Card
	attempts, err := r.Do(ctx, CardsRequest(notes), need.Tier, func(text string) (err error) {
		cards, err = ParseCards(text, notes)
		return err
	})
	return cards, Receipt{need.Tier, need.Reason, attempts}, err
}

// Ask answers a question. "Not in the notes" is only believed when the last
// model in line says so, because small models give up too early.
func Ask(ctx context.Context, r *router.Router, notes, question string) (Answer, Receipt, error) {
	need := AskNeed(notes, question)
	var answer Answer
	var last error
	attempts, err := r.Do(ctx, AskRequest(notes, question), need.Tier, func(text string) error {
		answer, last = ParseAnswer(text, notes, question)
		return last
	})
	receipt := Receipt{need.Tier, need.Reason, attempts}
	if errors.Is(err, router.ErrNoAnswer) {
		answer = Answer{}
		if errors.Is(last, ErrNotFound) && attempts[len(attempts)-1].Outcome == "rejected" {
			err = nil
		}
	}
	return answer, receipt, err
}
