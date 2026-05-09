package ai

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Client wraps an Eino chat model.
type Client struct {
	chatModel model.ChatModel
}

var Global *Client

// Init creates the global Eino client.
func Init(ctx context.Context, apiKey, baseURL, modelName string) error {
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   modelName,
	})
	if err != nil {
		return fmt.Errorf("eino openai.NewChatModel: %w", err)
	}
	Global = &Client{chatModel: chatModel}
	return nil
}

// Chat sends a conversation to the LLM and returns its response text.
// systemPrompt is prepended as a System message.
// history is a list of prior {role, content} pairs.
// userMessage is the current HR question.
func (c *Client) Chat(ctx context.Context, systemPrompt string, history []*schema.Message, userMessage string) (string, error) {
	messages := make([]*schema.Message, 0, len(history)+2)
	messages = append(messages, schema.SystemMessage(systemPrompt))
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(userMessage))

	resp, err := c.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("chatModel.Generate: %w", err)
	}
	if resp == nil {
		return "", fmt.Errorf("LLM returned nil response")
	}
	return resp.Content, nil
}
