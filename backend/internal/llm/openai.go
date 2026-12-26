package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// OpenAI speaks the chat completions format. Ollama, OpenAI, Gemini and
// Mistral all offer it, so one client covers the four of them.
type OpenAI struct {
	BaseURL         string
	Key             string
	Temperature     *float64
	ReasoningEffort string
}

func (o OpenAI) Complete(ctx context.Context, model string, req Request) (Response, error) {
	payload := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": req.System},
			{"role": "user", "content": req.Prompt},
		},
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name": req.Task, "strict": true, "schema": req.Schema,
			},
		},
	}
	if o.Temperature != nil {
		payload["temperature"] = *o.Temperature
	}
	if o.ReasoningEffort != "" {
		payload["reasoning_effort"] = o.ReasoningEffort
	}
	// OpenAI renamed this field. The others still use the old name.
	if o.BaseURL == "https://api.openai.com/v1" {
		payload["max_completion_tokens"] = req.MaxTokens
	} else {
		payload["max_tokens"] = req.MaxTokens
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Response{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Response{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if o.Key != "" {
		httpReq.Header.Set("Authorization", "Bearer "+o.Key)
	}
	res, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return Response{}, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return Response{}, err
	}
	if res.StatusCode != http.StatusOK {
		return Response{}, fmt.Errorf("status %d", res.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Response{}, err
	}
	if len(out.Choices) == 0 {
		return Response{}, fmt.Errorf("the reply has no choices")
	}
	return Response{
		Text:      out.Choices[0].Message.Content,
		InTokens:  out.Usage.PromptTokens,
		OutTokens: out.Usage.CompletionTokens,
	}, nil
}
