// Routebench asks the same questions with the small model alone, the large
// model alone and the router, and counts what a student would have seen.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/rubak714/recallroute/backend/internal/llm"
	"github.com/rubak714/recallroute/backend/internal/router"
	"github.com/rubak714/recallroute/backend/internal/study"
)

type question struct {
	Q      string   `json:"q"`
	Expect []string `json:"expect"` // every pattern has to appear in the answer
	Forbid []string `json:"forbid"` // and none of these
	Absent bool     `json:"absent"` // the notes do not contain the answer
}

type topic struct {
	Title     string     `json:"title"`
	Notes     string     `json:"notes"`
	Questions []question `json:"questions"`
}

type result struct {
	Policy   string           `json:"policy"`
	Topic    string           `json:"topic"`
	Task     string           `json:"task"`
	Question string           `json:"question,omitempty"`
	Verdict  string           `json:"verdict"` // right, wrong or none
	Answer   string           `json:"answer,omitempty"`
	Quote    string           `json:"quote,omitempty"`
	Accepted bool             `json:"accepted"` // passed the checks, or would have
	Wanted   int              `json:"cards_wanted,omitempty"`
	Passed   int              `json:"cards_passed,omitempty"`
	MS       int64            `json:"ms"`
	Attempts []router.Attempt `json:"attempts"`
}

func judge(q question, a study.Answer) string {
	if !a.Found {
		if q.Absent {
			return "right"
		}
		return "none"
	}
	if q.Absent {
		return "wrong"
	}
	for _, pattern := range q.Expect {
		if !regexp.MustCompile("(?i)" + pattern).MatchString(a.Answer) {
			return "wrong"
		}
	}
	for _, pattern := range q.Forbid {
		if regexp.MustCompile("(?i)" + pattern).MatchString(a.Answer) {
			return "wrong"
		}
	}
	return "right"
}

// alone asks one model without any check, like an app without a router would.
func alone(ctx context.Context, m llm.Model, t topic, q question) (study.Answer, []router.Attempt) {
	var a study.Answer
	attempts, err := router.New([]llm.Model{m}).Do(ctx, study.AskRequest(t.Notes, q.Q), m.Tier, func(text string) error {
		return json.Unmarshal([]byte(text), &a)
	})
	if err != nil {
		return study.Answer{}, attempts
	}
	return a, attempts
}

func run(ctx context.Context, policy, tasks string, models []llm.Model, topics []topic) []result {
	// One router for the whole policy, so that it learns how fast the models are.
	r := router.New(models)
	var out []result
	add := func(res result, start time.Time) {
		res.Policy, res.MS = policy, time.Since(start).Milliseconds()
		out = append(out, res)
		log.Printf("%-6s %-5s %-5s %6d ms  %s%s", policy, res.Task, res.Verdict, res.MS, res.Topic+": ", res.Question)
	}
	for _, t := range topics {
		for _, q := range t.Questions {
			start := time.Now()
			var a study.Answer
			var attempts []router.Attempt
			if policy == "routed" {
				var receipt study.Receipt
				a, receipt, _ = study.Ask(ctx, r, t.Notes, q.Q)
				attempts = receipt.Attempts
			} else {
				a, attempts = alone(ctx, models[0], t, q)
			}
			raw, _ := json.Marshal(a)
			_, problem := study.ParseAnswer(string(raw), t.Notes, q.Q)
			add(result{Topic: t.Title, Task: "ask", Question: q.Q, Accepted: problem == nil, Verdict: judge(q, a), Answer: a.Answer, Quote: a.Quote, Attempts: attempts}, start)
		}
		if !strings.Contains(tasks, "cards") {
			continue
		}
		start := time.Now()
		cards, receipt, err := study.MakeCards(ctx, r, t.Notes)
		verdict := "right"
		if errors.Is(err, router.ErrNoAnswer) {
			verdict = "none"
		}
		add(result{Topic: t.Title, Task: "cards", Verdict: verdict, Wanted: study.CardCount(t.Notes), Passed: len(cards), Attempts: receipt.Attempts}, start)
	}
	return out
}

func main() {
	models := flag.String("models", "models/local.json", "models file with one model for each tier")
	questions := flag.String("questions", "eval/dev.json", "questions with the expected answers")
	save := flag.String("save", "eval/dev-results.json", "where every single answer is saved")
	policies := flag.String("policies", "small,large,routed", "which of the three to run")
	tasks := flag.String("tasks", "ask,cards", "leave out cards for a quick look")
	flag.Parse()

	all, err := llm.LoadModels(*models)
	if err != nil {
		log.Fatal(err)
	}
	raw, err := os.ReadFile(*questions)
	if err != nil {
		log.Fatal(err)
	}
	var topics []topic
	if err := json.Unmarshal(raw, &topics); err != nil {
		log.Fatal(err)
	}
	tier := func(n int) []llm.Model {
		return slices.DeleteFunc(slices.Clone(all), func(m llm.Model) bool { return m.Tier != n })
	}
	ctx := context.Background()
	var results []result
	for _, p := range []struct {
		name   string
		models []llm.Model
	}{{"small", tier(1)}, {"large", tier(2)}, {"routed", all}} {
		if !strings.Contains(*policies, p.name) {
			continue
		}
		// The first call loads the model into memory. That is not part of the race.
		for _, m := range p.models {
			_, _ = alone(ctx, m, topics[0], topics[0].Questions[0])
		}
		results = append(results, run(ctx, p.name, *tasks, p.models, topics)...)
		// Saved after every round, so that an interrupted run is not lost.
		raw, _ = json.MarshalIndent(results, "", " ")
		if err := os.WriteFile(*save, append(raw, '\n'), 0o644); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println(table(results))
}

// table sums the results up in Markdown, for the README.
func table(results []result) string {
	var b strings.Builder
	b.WriteString("| | Right | Wrong answer shown | No answer | Typical wait | Slowest 5 % | Cards that passed |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, p := range []struct{ name, label string }{
		{"small", "Small model alone, no checks"}, {"large", "Large model alone, no checks"}, {"routed", "**Router with checks**"},
	} {
		count := map[string]int{}
		var ms []int64
		wanted, passed := 0, 0
		for _, r := range results {
			switch {
			case r.Policy != p.name:
			case r.Task == "cards":
				wanted, passed = wanted+r.Wanted, passed+r.Passed
			default:
				count[r.Verdict]++
				ms = append(ms, r.MS)
			}
		}
		if len(ms) == 0 {
			continue
		}
		slices.Sort(ms)
		at := func(q float64) float64 { return float64(ms[int(q*float64(len(ms)-1))]) / 1000 }
		fmt.Fprintf(&b, "| %s | %d of %d | %d | %d | %.1f s | over %.1f s | %d of %d |\n",
			p.label, count["right"], len(ms), count["wrong"], count["none"], at(0.5), at(0.95), passed, wanted)
	}
	return b.String()
}
