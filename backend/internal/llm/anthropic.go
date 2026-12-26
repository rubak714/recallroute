package llm

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

type Anthropic struct{ client anthropic.Client }

// NewAnthropic turns off the SDK's own retries, because the router's next
// model is the retry.
func NewAnthropic(key, baseURL string) Anthropic {
	opts := []option.RequestOption{option.WithAPIKey(key), option.WithMaxRetries(0)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	return Anthropic{client: anthropic.NewClient(opts...)}
}

func (a Anthropic) Complete(ctx context.Context, model string, req Request) (Response, error) {
	msg, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     model,
		MaxTokens: int64(req.MaxTokens),
		System:    []anthropic.TextBlockParam{{Text: req.System}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(req.Prompt))},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: "low",
			Format: anthropic.JSONOutputFormatParam{Schema: req.Schema},
		},
	})
	if err != nil {
		return Response{}, err
	}
	if msg.StopReason != "end_turn" {
		return Response{}, fmt.Errorf("stopped early: %s", msg.StopReason)
	}
	out := Response{InTokens: int(msg.Usage.InputTokens), OutTokens: int(msg.Usage.OutputTokens)}
	for _, block := range msg.Content {
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			out.Text += text.Text
		}
	}
	return out, nil
}
