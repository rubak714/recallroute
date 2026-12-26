// Package api is the HTTP side of the service.
package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/open-spaced-repetition/go-fsrs/v4"

	"github.com/rubak714/recallroute/backend/internal/router"
	"github.com/rubak714/recallroute/backend/internal/store"
	"github.com/rubak714/recallroute/backend/internal/study"
)

type API struct {
	Store  *store.Store
	Router *router.Router
	Now    func() time.Time
}

// problem is an error the student may see. Every other error is logged and
// answered with a plain 500.
type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }

type handler func(w http.ResponseWriter, r *http.Request, user int64) (any, error)

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("POST /v1/users", a.createUser)
	for pattern, h := range map[string]handler{
		"GET /v1/notes":              a.notes,
		"POST /v1/notes":             a.createNote,
		"GET /v1/notes/{id}":         a.note,
		"DELETE /v1/notes/{id}":      a.deleteNote,
		"POST /v1/notes/{id}/cards":  a.makeCards,
		"POST /v1/notes/{id}/ask":    a.ask,
		"GET /v1/reviews":            a.reviews,
		"POST /v1/cards/{id}/review": a.review,
		"GET /v1/routes":             a.routes,
	} {
		mux.HandleFunc(pattern, a.withUser(h))
	}
	return mux
}

func (a *API) withUser(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		user, err := a.Store.UserID(r.Context(), token)
		if errors.Is(err, store.ErrNotFound) {
			err = problem{http.StatusUnauthorized, "Unknown token."}
		}
		var reply any
		if err == nil {
			reply, err = h(w, r, user)
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		send(w, http.StatusOK, reply)
	}
}

func send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	var p problem
	switch {
	case r.Context().Err() != nil: // nobody is listening any more
		return
	case errors.As(err, &p):
	case errors.Is(err, store.ErrNotFound):
		p = problem{http.StatusNotFound, "Not found."}
	case errors.Is(err, store.ErrNotDue):
		p = problem{http.StatusConflict, "This card is not due yet."}
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		p = problem{http.StatusInternalServerError, "Something went wrong on the server."}
	}
	send(w, p.status, map[string]string{"error": p.message})
}

func read(r *http.Request, into any) error {
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		return problem{http.StatusBadRequest, "The request is not valid JSON or is too long."}
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, store.ErrNotFound
	}
	return id, nil
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if err := a.Store.Ping(r.Context()); err != nil {
		send(w, http.StatusServiceUnavailable, map[string]string{"status": "no database"})
		return
	}
	send(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) createUser(w http.ResponseWriter, r *http.Request) {
	token := rand.Text()
	if err := a.Store.CreateUser(r.Context(), token); err != nil {
		fail(w, r, err)
		return
	}
	send(w, http.StatusOK, map[string]string{"token": token})
}

func (a *API) notes(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	return a.Store.Notes(r.Context(), user, a.Now())
}

func (a *API) createNote(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	var in struct{ Title, Body string }
	if err := read(r, &in); err != nil {
		return nil, err
	}
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	switch {
	case in.Title == "" || utf8.RuneCountInString(in.Title) > 120:
		return nil, problem{http.StatusBadRequest, "The title needs 1 to 120 characters."}
	case utf8.RuneCountInString(in.Body) < 80:
		return nil, problem{http.StatusBadRequest, "The notes need at least 80 characters."}
	case utf8.RuneCountInString(in.Body) > study.MaxNoteChars:
		return nil, problem{http.StatusBadRequest, "The notes are longer than 8000 characters, please split them."}
	}
	id, err := a.Store.CreateNote(r.Context(), user, in.Title, in.Body)
	return map[string]int64{"id": id}, err
}

func (a *API) note(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	note, err := a.Store.Note(r.Context(), user, id, a.Now())
	if err != nil {
		return nil, err
	}
	cards, err := a.Store.NoteCards(r.Context(), user, id)
	return map[string]any{"note": note, "cards": cards}, err
}

func (a *API) deleteNote(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	return map[string]bool{"deleted": true}, a.Store.DeleteNote(r.Context(), user, id)
}

type dueCard struct {
	store.Card
	// Next says how many seconds each rating would send the card away for.
	Next map[string]int64 `json:"next"`
}

var ratings = map[string]fsrs.Rating{"again": fsrs.Again, "hard": fsrs.Hard, "good": fsrs.Good, "easy": fsrs.Easy}

func (a *API) reviews(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	now := a.Now()
	cards, err := a.Store.DueCards(r.Context(), user, now)
	if err != nil {
		return nil, err
	}
	scheduler := fsrs.NewFSRS(fsrs.DefaultParam())
	due := make([]dueCard, 0, len(cards))
	for _, c := range cards {
		preview, err := scheduler.Repeat(c.SRS, now)
		if err != nil {
			return nil, err
		}
		next := map[string]int64{}
		for name, rating := range ratings {
			next[name] = int64(preview[rating].Card.Due.Sub(now).Seconds())
		}
		due = append(due, dueCard{c, next})
	}
	return due, nil
}

func (a *API) review(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Rating string }
	if err := read(r, &in); err != nil {
		return nil, err
	}
	rating, ok := ratings[in.Rating]
	if !ok {
		return nil, problem{http.StatusBadRequest, "Rating must be again, hard, good or easy."}
	}
	due, err := a.Store.Review(r.Context(), user, id, rating, a.Now())
	return map[string]time.Time{"due": due}, err
}

func (a *API) routes(_ http.ResponseWriter, r *http.Request, user int64) (any, error) {
	models, err := a.Store.ModelStats(r.Context(), user)
	if err != nil {
		return nil, err
	}
	recent, err := a.Store.RecentRoutes(r.Context(), user)
	return map[string]any{"models": models, "recent": recent}, err
}
