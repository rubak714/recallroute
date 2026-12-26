package router

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/rubak714/recallroute/backend/internal/llm"
)

// fake replies with text, or fails with err, or hangs until it is cancelled.
type fake struct {
	text  string
	err   error
	hang  bool
	calls int
}

func (f *fake) Complete(ctx context.Context, _ string, _ llm.Request) (llm.Response, error) {
	f.calls++
	if f.hang {
		<-ctx.Done()
		return llm.Response{}, ctx.Err()
	}
	return llm.Response{Text: f.text, InTokens: 1000, OutTokens: 100}, f.err
}

func model(name string, tier int, price float64, f *fake) llm.Model {
	return llm.Model{Name: name, Tier: tier, InputPerMTok: price, TimeoutS: 1, Client: f}
}

func onlyGood(text string) error {
	if text != "good" {
		return errors.New("bad answer")
	}
	return nil
}

func names(attempts []Attempt) (out []string) {
	for _, a := range attempts {
		out = append(out, a.Model+" "+a.Outcome)
	}
	return out
}

func TestRoutes(t *testing.T) {
	down := errors.New("status 503")
	for name, tc := range map[string]struct {
		need   int
		models []llm.Model
		want   []string
		fails  bool
	}{
		"easy work goes to the cheapest model": {1, []llm.Model{
			model("big", 2, 5, &fake{text: "good"}), model("small", 1, 1, &fake{text: "good"}),
		}, []string{"small ok"}, false},
		"hard work skips the small model": {2, []llm.Model{
			model("small", 1, 1, &fake{text: "good"}), model("big", 2, 5, &fake{text: "good"}),
		}, []string{"big ok"}, false},
		"a bad answer moves up, not sideways": {1, []llm.Model{
			model("small", 1, 1, &fake{text: "bad"}), model("small2", 1, 2, &fake{text: "good"}), model("big", 2, 5, &fake{text: "good"}),
		}, []string{"small rejected", "big ok"}, false},
		"an error moves sideways": {1, []llm.Model{
			model("small", 1, 1, &fake{err: down}), model("small2", 1, 2, &fake{text: "good"}), model("big", 2, 5, &fake{text: "good"}),
		}, []string{"small error", "small2 ok"}, false},
		"a small model is better than none": {2, []llm.Model{
			model("small", 1, 1, &fake{text: "good"}), model("big", 2, 5, &fake{err: down}),
		}, []string{"big error", "small ok"}, false},
		"a bad answer from the big model is not retried on a small one": {2, []llm.Model{
			model("small", 1, 1, &fake{text: "good"}), model("big", 2, 5, &fake{text: "bad"}),
		}, []string{"big rejected"}, true},
		"everything is down": {1, []llm.Model{
			model("small", 1, 1, &fake{err: down}), model("big", 2, 5, &fake{err: down}),
		}, []string{"small error", "big error"}, true},
		"a model that hangs is given up": {1, []llm.Model{
			model("small", 1, 1, &fake{hang: true}), model("big", 2, 5, &fake{text: "good"}),
		}, []string{"small error", "big ok"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			attempts, err := New(tc.models).Do(context.Background(), llm.Request{Task: "ask"}, tc.need, onlyGood)
			if !slices.Equal(names(attempts), tc.want) || (err != nil) != tc.fails {
				t.Fatalf("got %v, %v; want %v", names(attempts), err, tc.want)
			}
		})
	}
}

func TestAModelThatKeepsFailingIsRested(t *testing.T) {
	small, big := &fake{err: errors.New("down")}, &fake{text: "good"}
	r := New([]llm.Model{model("small", 1, 1, small), model("big", 2, 5, big)})
	clock := time.Now()
	r.now = func() time.Time { return clock }
	ask := func() { _, _ = r.Do(context.Background(), llm.Request{Task: "ask"}, 1, onlyGood) }

	for range 5 {
		ask()
	}
	if small.calls != breakAfter {
		t.Fatalf("the broken model was called %d times", small.calls)
	}
	clock = clock.Add(restFor + time.Second)
	small.err, small.text = nil, "good"
	ask()
	ask()
	if small.calls != breakAfter+2 {
		t.Fatal("the repaired model did not come back")
	}
}

func TestMeasuredLatencyChangesTheOrder(t *testing.T) {
	r := New([]llm.Model{model("a", 1, 0, &fake{}), model("b", 1, 0, &fake{})})
	r.record("a", "ask", 9000, nil)
	r.record("b", "ask", 500, nil)
	if first := r.rank("ask", 1)[0].Name; first != "b" {
		t.Fatalf("%s came first", first)
	}
	if first := r.rank("cards", 1)[0].Name; first != "a" {
		t.Fatal("latency of one task changed the order of another")
	}
}

func TestAStudentWhoLeavesIsNotTheModelsFault(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	small, big := &fake{hang: true}, &fake{text: "good"}
	r := New([]llm.Model{model("small", 1, 1, small), model("big", 2, 5, big)})
	if _, err := r.Do(ctx, llm.Request{Task: "ask"}, 1, onlyGood); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if big.calls != 0 || r.health["small"].errors != 0 {
		t.Fatal("the router went on, or blamed the model")
	}
}

func TestRejectedAttemptsStillCost(t *testing.T) {
	attempts, _ := New([]llm.Model{
		model("small", 1, 1, &fake{text: "bad"}), model("big", 2, 5, &fake{text: "good"}),
	}).Do(context.Background(), llm.Request{Task: "ask"}, 1, onlyGood)
	if attempts[0].CostUSD != 0.001 || attempts[1].CostUSD != 0.005 {
		t.Fatalf("%+v", attempts)
	}
}
