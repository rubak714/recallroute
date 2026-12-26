// Package router picks which model answers a request, and what happens next
// when that model fails or gives an answer that does not pass its check.
package router

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/rubak714/recallroute/backend/internal/llm"
)

const (
	// What one second of waiting is worth, in dollars. It turns price and
	// latency into one number that models can be ranked by.
	dollarsPerSecond = 0.0002

	breakAfter = 3                // errors in a row before a model is rested
	restFor    = 30 * time.Second // how long it goes to the back of the queue
)

// ErrNoAnswer means every suitable model failed or was rejected.
var ErrNoAnswer = errors.New("no model gave an answer that passed the checks")

type Attempt struct {
	Model     string  `json:"model"`
	Tier      int     `json:"tier"`
	Outcome   string  `json:"outcome"` // ok, rejected or error
	Reason    string  `json:"reason,omitempty"`
	LatencyMS int64   `json:"latency_ms"`
	InTokens  int     `json:"in_tokens"`
	OutTokens int     `json:"out_tokens"`
	CostUSD   float64 `json:"cost_usd"`
}

type health struct {
	latencyMS map[string]float64 // moving average per task
	errors    int                // in a row
	restUntil time.Time
}

type Router struct {
	models []llm.Model
	now    func() time.Time

	mu     sync.Mutex
	health map[string]*health
}

func New(models []llm.Model) *Router {
	r := &Router{models: models, now: time.Now, health: map[string]*health{}}
	for _, m := range models {
		r.health[m.Name] = &health{latencyMS: map[string]float64{}}
	}
	return r
}

// Do sends req to the best model for the needed tier and returns every attempt.
//
// Two rules decide what comes after a failure. An error (timeout, 500, no
// connection) says nothing about ability, so the next model in line gets a try,
// whatever its tier. An answer that fails check does say something, so
// only a higher tier is tried after it.
func (r *Router) Do(ctx context.Context, req llm.Request, need int, check func(text string) error) ([]Attempt, error) {
	var attempts []Attempt
	rejectedTier := 0
	for _, m := range r.rank(req.Task, need) {
		if m.Tier <= rejectedTier {
			continue
		}
		start := time.Now()
		callCtx, cancel := context.WithTimeout(ctx, m.Timeout())
		res, err := m.Client.Complete(callCtx, m.Name, req)
		cancel()
		if ctx.Err() != nil { // the student left; not the model's fault
			return attempts, ctx.Err()
		}
		took := time.Since(start).Milliseconds()
		r.record(m.Name, req.Task, float64(took), err)

		a := Attempt{
			Model: m.Name, Tier: m.Tier, Outcome: "ok", LatencyMS: took,
			InTokens: res.InTokens, OutTokens: res.OutTokens, CostUSD: m.Cost(res),
		}
		if err != nil {
			a.Outcome, a.Reason = "error", err.Error()
		} else if err := check(res.Text); err != nil {
			a.Outcome, a.Reason = "rejected", err.Error()
			rejectedTier = m.Tier
		}
		attempts = append(attempts, a)
		if a.Outcome == "ok" {
			return attempts, nil
		}
	}
	return attempts, ErrNoAnswer
}

// rank puts models that are good enough first, cheapest and fastest leading.
// Weaker models follow as a last resort, and resting models go to the end.
func (r *Router) rank(task string, need int) []llm.Model {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	group := func(m llm.Model) int {
		switch {
		case now.Before(r.health[m.Name].restUntil):
			return 2
		case m.Tier < need:
			return 1
		}
		return 0
	}
	// A typical request here is about 1000 tokens in and 200 out.
	typical := llm.Response{InTokens: 1000, OutTokens: 200}
	score := func(m llm.Model) float64 {
		ms, seen := r.health[m.Name].latencyMS[task]
		if !seen {
			ms = m.TypicalMS
		}
		return m.Cost(typical) + ms/1000*dollarsPerSecond
	}
	ranked := slices.Clone(r.models)
	slices.SortStableFunc(ranked, func(a, b llm.Model) int {
		if d := group(a) - group(b); d != 0 {
			return d
		}
		if d := score(a) - score(b); d < 0 {
			return -1
		} else if d > 0 {
			return 1
		}
		return a.Tier - b.Tier
	})
	return ranked
}

func (r *Router) record(model, task string, ms float64, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	h := r.health[model]
	if err != nil {
		h.errors++
		if h.errors >= breakAfter {
			h.restUntil = r.now().Add(restFor)
		}
		return
	}
	h.errors = 0
	h.restUntil = time.Time{}
	if old, seen := h.latencyMS[task]; seen {
		ms = 0.7*old + 0.3*ms
	}
	h.latencyMS[task] = ms
}
