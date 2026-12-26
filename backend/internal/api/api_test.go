package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rubak714/recallroute/backend/internal/llm"
	"github.com/rubak714/recallroute/backend/internal/router"
	"github.com/rubak714/recallroute/backend/internal/store"
)

const body = `Rome began as a small settlement on the Tiber.
The Republic was governed by two consuls elected every year.
Hannibal crossed the Alps with elephants during the Second Punic War.
Augustus became the first emperor in 27 BC.`

type client struct {
	t     *testing.T
	h     http.Handler
	token string
}

// call sends a request and returns the status and the decoded reply.
func (c client) call(method, path string, in any) (int, map[string]any) {
	c.t.Helper()
	raw, _ := json.Marshal(in)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+c.token)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		c.t.Fatalf("%s %s: %s", method, path, rec.Body)
	}
	if list, ok := out.([]any); ok {
		return rec.Code, map[string]any{"list": list}
	}
	return rec.Code, out.(map[string]any)
}

// setup needs a real PostgreSQL, because the rules live in the queries.
func setup(t *testing.T) (*API, func() client) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	a := &API{Store: db, Now: time.Now, Router: router.New([]llm.Model{
		{Name: "demo", Tier: 1, TimeoutS: 5, Client: llm.Demo{}},
	})}
	h := a.Handler()
	return a, func() client {
		_, out := client{t: t, h: h}.call("POST", "/v1/users", nil)
		return client{t, h, out["token"].(string)}
	}
}

func (c client) newNote() string {
	c.t.Helper()
	status, out := c.call("POST", "/v1/notes", map[string]string{"title": "Rome", "body": body})
	if status != 200 {
		c.t.Fatalf("%d %v", status, out)
	}
	raw, _ := json.Marshal(out["id"])
	return "/v1/notes/" + string(raw)
}

func cardPath(card any) string {
	raw, _ := json.Marshal(card.(map[string]any)["id"])
	return "/v1/cards/" + string(raw) + "/review"
}

func TestFromNoteToReview(t *testing.T) {
	a, user := setup(t)
	c := user()
	note := c.newNote()

	status, out := c.call("POST", note+"/cards", nil)
	cards := out["cards"].([]any)
	if status != 200 || len(cards) < 3 {
		t.Fatalf("%d %v", status, out)
	}
	// Asking again does not make copies.
	if _, out = c.call("POST", note+"/cards", nil); len(out["cards"].([]any)) != len(cards) {
		t.Fatalf("%d cards became %d", len(cards), len(out["cards"].([]any)))
	}

	_, due := c.call("GET", "/v1/reviews", nil)
	first := due["list"].([]any)[0]
	next := first.(map[string]any)["next"].(map[string]any)
	if !(next["again"].(float64) < next["good"].(float64) && next["good"].(float64) < next["easy"].(float64)) {
		t.Fatalf("the intervals do not grow: %v", next)
	}

	if status, out = c.call("POST", cardPath(first), map[string]string{"rating": "easy"}); status != 200 {
		t.Fatalf("%d %v", status, out)
	}
	if status, _ = c.call("POST", cardPath(first), map[string]string{"rating": "easy"}); status != 409 {
		t.Fatalf("a second tap was counted, status %d", status)
	}
	if _, after := c.call("GET", "/v1/reviews", nil); len(after["list"].([]any)) != len(due["list"].([]any))-1 {
		t.Fatal("the reviewed card is still due")
	}

	a.Now = func() time.Time { return time.Now().Add(60 * 24 * time.Hour) }
	if _, later := c.call("GET", "/v1/reviews", nil); len(later["list"].([]any)) != len(due["list"].([]any)) {
		t.Fatal("the card did not come back after two months")
	}
}

func TestAskKeepsAReceipt(t *testing.T) {
	_, user := setup(t)
	c := user()
	note := c.newNote()
	status, out := c.call("POST", note+"/ask", map[string]string{"question": "Who crossed the Alps with elephants?"})
	answer := out["answer"].(map[string]any)
	if status != 200 || answer["found"] != true || !strings.Contains(answer["quote"].(string), "Hannibal") {
		t.Fatalf("%d %v", status, out)
	}
	_, routes := c.call("GET", "/v1/routes", nil)
	recent := routes["recent"].([]any)
	if len(recent) != 1 || len(routes["models"].([]any)) != 1 {
		t.Fatalf("%v", routes)
	}
	raw, _ := json.Marshal(routes)
	if strings.Contains(string(raw), "elephants") {
		t.Fatal("the log contains the question")
	}
}

func TestStudentsCannotSeeEachOther(t *testing.T) {
	_, user := setup(t)
	anna, ben := user(), user()
	note := anna.newNote()
	_, out := anna.call("POST", note+"/cards", nil)
	card := cardPath(out["cards"].([]any)[0])

	for _, call := range []struct {
		method, path string
		in           any
	}{
		{"GET", note, nil}, {"DELETE", note, nil}, {"POST", note + "/cards", nil},
		{"POST", note + "/ask", map[string]string{"question": "Who was first?"}},
		{"POST", card, map[string]string{"rating": "good"}},
	} {
		if status, _ := ben.call(call.method, call.path, call.in); status != 404 {
			t.Errorf("%s %s: status %d", call.method, call.path, status)
		}
	}
	if _, out := ben.call("GET", "/v1/reviews", nil); len(out["list"].([]any)) != 0 {
		t.Error("Ben sees Anna's cards")
	}
	if status, _ := (client{t, anna.h, "wrong"}).call("GET", "/v1/notes", nil); status != 401 {
		t.Errorf("a wrong token got status %d", status)
	}
}

func TestBadInput(t *testing.T) {
	_, user := setup(t)
	c := user()
	note := c.newNote()
	for name, in := range map[string]struct {
		path string
		body any
	}{
		"no title":       {"/v1/notes", map[string]string{"body": body}},
		"short notes":    {"/v1/notes", map[string]string{"title": "x", "body": "too short"}},
		"long notes":     {"/v1/notes", map[string]string{"title": "x", "body": strings.Repeat("a", 8001)}},
		"huge request":   {"/v1/notes", map[string]string{"title": "x", "body": strings.Repeat("a", 100_000)}},
		"not an object":  {"/v1/notes", "hello"},
		"empty question": {note + "/ask", map[string]string{"question": " "}},
	} {
		if status, out := c.call("POST", in.path, in.body); status != 400 || out["error"] == "" {
			t.Errorf("%s: %d %v", name, status, out)
		}
	}
	if status, _ := c.call("GET", "/v1/notes/abc", nil); status != 404 {
		t.Errorf("status %d", status)
	}
}

func TestTwoTapsAtTheSameMomentCountOnce(t *testing.T) {
	_, user := setup(t)
	c := user()
	_, out := c.call("POST", c.newNote()+"/cards", nil)
	card := cardPath(out["cards"].([]any)[0])
	results := make(chan int, 10)
	for range 10 {
		go func() {
			status, _ := c.call("POST", card, map[string]string{"rating": "good"})
			results <- status
		}()
	}
	ok := 0
	for range 10 {
		if <-results == 200 {
			ok++
		}
	}
	if ok != 1 {
		t.Fatalf("%d of 10 taps counted", ok)
	}
}

func TestDeletingANoteTakesItsCards(t *testing.T) {
	_, user := setup(t)
	c := user()
	note := c.newNote()
	c.call("POST", note+"/cards", nil)
	if status, _ := c.call("DELETE", note, nil); status != 200 {
		t.Fatalf("status %d", status)
	}
	if _, out := c.call("GET", "/v1/reviews", nil); len(out["list"].([]any)) != 0 {
		t.Fatal("cards of a deleted note are still due")
	}
}
