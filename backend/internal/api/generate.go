package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/rubak714/recallroute/backend/internal/router"
	"github.com/rubak714/recallroute/backend/internal/study"
)

// logRoute also runs when the student has left, because the calls still cost money.
func (a *API) logRoute(ctx context.Context, user int64, task string, route study.Receipt) {
	err := a.Store.LogAttempts(context.WithoutCancel(ctx), user, uuid.NewString(), task, route.Need, route.Attempts)
	if err != nil {
		log.Printf("could not log a route: %v", err)
	}
}

func generationError(err error) error {
	if errors.Is(err, router.ErrNoAnswer) {
		return problem{http.StatusBadGateway, "No model gave an answer that your notes can prove, please try again."}
	}
	return err
}

func (a *API) makeCards(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	note, err := a.Store.Note(r.Context(), user, id, a.Now())
	if err != nil {
		return nil, err
	}
	cards, route, err := study.MakeCards(r.Context(), a.Router, note.Body)
	a.logRoute(r.Context(), user, "cards", route)
	if err != nil {
		return nil, generationError(err)
	}
	if err := a.Store.AddCards(r.Context(), id, cards, a.Now()); err != nil {
		return nil, err
	}
	all, err := a.Store.NoteCards(r.Context(), user, id)
	return map[string]any{"cards": all, "route": route}, err
}

func (a *API) ask(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Question string }
	if err := read(r, &in); err != nil {
		return nil, err
	}
	in.Question = strings.TrimSpace(in.Question)
	if n := utf8.RuneCountInString(in.Question); n < 3 || n > 500 {
		return nil, problem{http.StatusBadRequest, "The question needs 3 to 500 characters."}
	}
	note, err := a.Store.Note(r.Context(), user, id, a.Now())
	if err != nil {
		return nil, err
	}
	answer, route, err := study.Ask(r.Context(), a.Router, note.Body, in.Question)
	a.logRoute(r.Context(), user, "ask", route)
	return map[string]any{"answer": answer, "route": route}, generationError(err)
}
