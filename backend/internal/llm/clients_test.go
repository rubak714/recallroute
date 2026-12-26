package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// fakeAPI answers every call with reply and hands back what it was sent.
func fakeAPI(t *testing.T, status int, reply string) (url string, got *http.Request, body map[string]any) {
	t.Helper()
	got, body = &http.Request{}, map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = *r
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, got, body
}

var ask = Request{Task: "ask", System: "sys", Prompt: "hi", Schema: map[string]any{"type": "object"}, MaxTokens: 50}

func TestOpenAIFormat(t *testing.T) {
	url, got, body := fakeAPI(t, 200, `{"choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":7,"completion_tokens":2}}`)
	res, err := OpenAI{BaseURL: url, Key: "k"}.Complete(context.Background(), "some-model", ask)
	if err != nil || res != (Response{Text: "{}", InTokens: 7, OutTokens: 2}) {
		t.Fatalf("%+v, %v", res, err)
	}
	if got.URL.Path != "/chat/completions" || got.Header.Get("Authorization") != "Bearer k" {
		t.Fatalf("path %s, headers %v", got.URL.Path, got.Header)
	}
	if body["model"] != "some-model" || body["response_format"].(map[string]any)["type"] != "json_schema" {
		t.Fatalf("body %v", body)
	}
}

func TestOpenAIErrors(t *testing.T) {
	for reply, status := range map[string]int{`{"error":"busy"}`: 500, `{"choices":[]}`: 200, `<html>`: 200} {
		url, _, _ := fakeAPI(t, status, reply)
		if _, err := (OpenAI{BaseURL: url}).Complete(context.Background(), "m", ask); err == nil {
			t.Errorf("status %d with %s passed", status, reply)
		}
	}
}

func TestAnthropicFormat(t *testing.T) {
	url, got, body := fakeAPI(t, 200, `{"id":"m","type":"message","role":"assistant","model":"x","stop_reason":"end_turn",
		"content":[{"type":"thinking","thinking":"","signature":"s"},{"type":"text","text":"{}"}],"usage":{"input_tokens":7,"output_tokens":2}}`)
	res, err := NewAnthropic("k", url).Complete(context.Background(), "some-model", ask)
	if err != nil || res != (Response{Text: "{}", InTokens: 7, OutTokens: 2}) {
		t.Fatalf("%+v, %v", res, err)
	}
	if got.URL.Path != "/v1/messages" || got.Header.Get("Authorization") != "Bearer k" {
		t.Fatalf("path %s", got.URL.Path)
	}
	format := body["output_config"].(map[string]any)["format"].(map[string]any)
	if format["type"] != "json_schema" {
		t.Fatalf("body %v", body)
	}
}

func TestAnthropicRefusalIsAnError(t *testing.T) {
	url, _, _ := fakeAPI(t, 200, `{"id":"m","type":"message","role":"assistant","stop_reason":"refusal","content":[],"usage":{}}`)
	if _, err := NewAnthropic("k", url).Complete(context.Background(), "m", ask); err == nil {
		t.Fatal("a refusal passed as an answer")
	}
}

func TestLoadModelsLeavesOutModelsWithoutAKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.json")
	_ = os.WriteFile(path, []byte(`[
		{"name":"local","provider":"demo","tier":1,"timeout_s":5},
		{"name":"paid","provider":"openai","tier":2,"timeout_s":5,"api_key_env":"RECALLROUTE_TEST_KEY"}]`), 0o600)
	models, err := LoadModels(path)
	if err != nil || len(models) != 1 || models[0].Name != "local" {
		t.Fatalf("%v, %v", models, err)
	}
	t.Setenv("RECALLROUTE_TEST_KEY", "k")
	if models, _ = LoadModels(path); len(models) != 2 {
		t.Fatalf("%v", models)
	}
}
