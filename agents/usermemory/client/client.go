package client

import (
	context "context"
	agents "github.com/elevenlabs/elevenlabs-go/agents"
	entities "github.com/elevenlabs/elevenlabs-go/agents/usermemory/entities"
	facts "github.com/elevenlabs/elevenlabs-go/agents/usermemory/facts"
	core "github.com/elevenlabs/elevenlabs-go/core"
	internal "github.com/elevenlabs/elevenlabs-go/internal"
	option "github.com/elevenlabs/elevenlabs-go/option"
	types "github.com/elevenlabs/elevenlabs-go/types"
)

type Client struct {
	WithRawResponse *RawClient

	Facts    *facts.Client
	Entities *entities.Client

	options *core.RequestOptions
	baseURL string
	caller  *internal.Caller
}

func NewClient(options *core.RequestOptions) *Client {
	return &Client{
		WithRawResponse: NewRawClient(options),
		Facts:           facts.NewClient(options),
		Entities:        entities.NewClient(options),
		options:         options,
		baseURL:         options.BaseURL,
		caller: internal.NewCaller(
			&internal.CallerParams{
				Client:         options.HTTPClient,
				MaxAttempts:    options.MaxAttempts,
				DisableRetries: options.DisableRetries,
			},
		),
	}
}

// Erase what this agent remembers about an end user: it stops drawing on their earlier conversations, and what it learned from them is deleted. With `opt_out`, it also stops remembering them in future ones. Other agents' memories of the user are kept. The conversations themselves are not deleted; use the Delete Conversation endpoint for that.
func (c *Client) Erase(ctx context.Context, agentId string, request *agents.EraseUserMemoryRequestModel, opts ...option.RequestOption) (*types.EraseUserMemoryResponseModel, error) {
	response, err := c.WithRawResponse.Erase(ctx, agentId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Get a copy of everything this agent remembers about an end user, to answer their request to access or take their data; each agent remembers its users separately. Conversations are not included; use the Get Conversation Details endpoint for those. Someone who reached you under identities that were never linked is a separate user for each.
func (c *Client) Export(ctx context.Context, agentId string, request *agents.ExportUserMemoryRequestModel, opts ...option.RequestOption) (*types.ExportUserMemoryResponseModel, error) {
	response, err := c.WithRawResponse.Export(ctx, agentId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
