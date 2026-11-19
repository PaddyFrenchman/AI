package coursesdk

import (
	"context"
	"encoding/json"
	"github.com/PaddyFrenchman/AI/examples/stage01"
	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

// Reuse the exact request/validation contract so the HTTP/SDK comparison is fair.
func Call(ctx context.Context, client openai.Client, model, question string, sources []stage01.Source) (stage01.Summary, error) {
	var answer stage01.Summary
	raw, err := stage01.Payload(model, question, sources)
	if err != nil {
		return answer, err
	}
	var params responses.ResponseNewParams
	if err = json.Unmarshal(raw, &params); err != nil {
		return answer, err
	}
	response, err := client.Responses.New(ctx, params)
	if err != nil {
		return answer, err
	}
	var envelope stage01.Envelope
	if err = json.Unmarshal([]byte(response.RawJSON()), &envelope); err != nil {
		return answer, err
	}
	text, err := stage01.Extract(envelope)
	if err != nil {
		return answer, err
	}
	allowed := map[string]bool{}
	for _, source := range sources {
		allowed[source.ID] = true
	}
	return stage01.Decode([]byte(text), allowed)
}
