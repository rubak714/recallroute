// Package llm talks to language models. Every provider answers the same
// request with JSON that should match a schema.
package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type Request struct {
	Task      string // "cards" or "ask"
	System    string
	Prompt    string
	Schema    map[string]any
	MaxTokens int

	// The raw parts of the prompt. Only the demo provider reads these.
	Notes    string
	Question string
}

type Response struct {
	Text      string
	InTokens  int
	OutTokens int
}

type Provider interface {
	Complete(ctx context.Context, model string, req Request) (Response, error)
}

// Model is one entry of a models file.
type Model struct {
	Name          string  `json:"name"`
	Provider      string  `json:"provider"` // demo, openai or anthropic
	BaseURL       string  `json:"base_url"`
	APIKeyEnv     string  `json:"api_key_env"`
	Tier          int     `json:"tier"` // 1 handles easy work, 2 handles hard work
	InputPerMTok  float64 `json:"input_per_mtok"`
	OutputPerMTok float64 `json:"output_per_mtok"`
	TypicalMS     float64 `json:"typical_ms"` // first guess, replaced by measured latency
	TimeoutS      int     `json:"timeout_s"`
	// Left out when not set, because the newest hosted models refuse it.
	Temperature     *float64 `json:"temperature"`
	ReasoningEffort string   `json:"reasoning_effort"`

	Client Provider `json:"-"`
}

func (m Model) Cost(r Response) float64 {
	return (float64(r.InTokens)*m.InputPerMTok + float64(r.OutTokens)*m.OutputPerMTok) / 1e6
}

func (m Model) Timeout() time.Duration { return time.Duration(m.TimeoutS) * time.Second }

// LoadModels reads a models file and leaves out models whose API key is not set.
func LoadModels(path string) ([]Model, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var all []Model
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var ready []Model
	for _, m := range all {
		if m.Tier < 1 || m.TimeoutS < 1 {
			return nil, fmt.Errorf("%s: %s needs a tier and a timeout_s", path, m.Name)
		}
		key := os.Getenv(m.APIKeyEnv)
		if m.APIKeyEnv != "" && key == "" {
			log.Printf("skipping %s: %s is not set", m.Name, m.APIKeyEnv)
			continue
		}
		switch m.Provider {
		case "demo":
			m.Client = Demo{}
		case "openai":
			m.Client = OpenAI{BaseURL: os.ExpandEnv(m.BaseURL), Key: key, Temperature: m.Temperature, ReasoningEffort: m.ReasoningEffort}
		case "anthropic":
			m.Client = NewAnthropic(key, m.BaseURL)
		default:
			return nil, fmt.Errorf("%s: unknown provider %q", path, m.Provider)
		}
		ready = append(ready, m)
	}
	if len(ready) == 0 {
		return nil, fmt.Errorf("%s: no model is ready to use", path)
	}
	return ready, nil
}
