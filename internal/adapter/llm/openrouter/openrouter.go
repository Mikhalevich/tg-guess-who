package openrouter

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/service/gamesvc"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

var (
	_ gamesvc.LLM = (*OpenRouter)(nil)
)

type OpenRouter struct {
	llm llms.Model
}

func New(model, token string) (*OpenRouter, error) {
	llm, err := openai.New(
		openai.WithModel(model),
		openai.WithBaseURL("https://openrouter.ai/api/v1"),
		openai.WithToken(token),
	)
	if err != nil {
		return nil, fmt.Errorf("create model: %w", err)
	}

	return &OpenRouter{
		llm: llm,
	}, nil
}

func (o *OpenRouter) Content(
	ctx context.Context,
	systemPromt string,
	messages []string,
) (string, error) {
	msgsContent := make([]llms.MessageContent, 0, len(messages)+1)

	msgsContent = append(msgsContent, llms.MessageContent{
		Role:  llms.ChatMessageTypeSystem,
		Parts: []llms.ContentPart{llms.TextContent{Text: systemPromt}},
	})

	for _, msg := range messages {
		msgsContent = append(msgsContent, llms.MessageContent{
			Role:  llms.ChatMessageTypeHuman,
			Parts: []llms.ContentPart{llms.TextContent{Text: msg}},
		})
	}

	resp, err := o.llm.GenerateContent(
		ctx,
		msgsContent,
		llms.WithJSONMode(),
		//nolint:mnd
		llms.WithTemperature(0.6),
	)

	if err != nil {
		return "", fmt.Errorf("generate content: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response choises")
	}

	return resp.Choices[0].Content, nil
}
