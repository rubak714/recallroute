package study

import (
	"context"
	"errors"
	"testing"

	"github.com/rubak714/recallroute/backend/internal/llm"
	"github.com/rubak714/recallroute/backend/internal/router"
)

type says struct {
	text string
	err  error
}

func (s says) Complete(context.Context, string, llm.Request) (llm.Response, error) {
	return llm.Response{Text: s.text}, s.err
}

func TestNotFoundNeedsTheLastModelInLine(t *testing.T) {
	const no = `{"found":false,"answer":"","quote":""}`
	const yes = `{"found":true,"answer":"In the thylakoid membrane.","quote":"The light reactions take place in the thylakoid membrane"}`
	for name, tc := range map[string]struct {
		small, big says
		found      bool
		fails      bool
	}{
		"small gives up, big finds it":     {says{text: no}, says{text: yes}, true, false},
		"both say it is not there":         {says{text: no}, says{text: no}, false, false},
		"nobody can confirm the small one": {says{text: no}, says{err: errors.New("down")}, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			r := router.New([]llm.Model{
				{Name: "small", Tier: 1, TimeoutS: 1, Client: tc.small},
				{Name: "big", Tier: 2, TimeoutS: 1, InputPerMTok: 1, Client: tc.big},
			})
			answer, route, err := Ask(context.Background(), r, notes, "Where do the light reactions take place?")
			if answer.Found != tc.found || (err != nil) != tc.fails || len(route.Attempts) != 2 {
				t.Fatalf("%+v, %+v, %v", answer, route, err)
			}
		})
	}
}
