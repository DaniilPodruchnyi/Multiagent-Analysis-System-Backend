package client

import (
	"context"

	"github.com/ollama/ollama/api"
)

type OllamaClient struct {
	client *api.Client
}

func NewOllamaClient() (*OllamaClient, error) {
	client, err := api.ClientFromEnvironment()
	if err != nil {
		return nil, err
	}

	return &OllamaClient{
		client: client,
	}, nil
}

func (c *OllamaClient) Chat(ctx context.Context, req *api.ChatRequest, fn api.ChatResponseFunc) error {
	return c.client.Chat(ctx, req, fn)
}
