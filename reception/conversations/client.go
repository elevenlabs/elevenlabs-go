package conversations

import (
	context "context"
	core "github.com/elevenlabs/elevenlabs-go/core"
	internal "github.com/elevenlabs/elevenlabs-go/internal"
	option "github.com/elevenlabs/elevenlabs-go/option"
	reception "github.com/elevenlabs/elevenlabs-go/reception"
	types "github.com/elevenlabs/elevenlabs-go/types"
	"io"
)

type Client struct {
	WithRawResponse *RawClient

	options *core.RequestOptions
	baseURL string
	caller  *internal.Caller
}

func NewClient(options *core.RequestOptions) *Client {
	return &Client{
		WithRawResponse: NewRawClient(options),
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

// Page through the workspace's receptionist conversations, newest first.
func (c *Client) List(ctx context.Context, request *reception.ListConversationsRequest, opts ...option.RequestOption) (*types.ReceptionConversationsPage, error) {
	response, err := c.WithRawResponse.List(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Read one conversation with its transcript, and the messages and knowledge gaps it left.
func (c *Client) Get(ctx context.Context, conversationId string, request *reception.GetConversationsRequest, opts ...option.RequestOption) (*types.ReceptionConversationDetail, error) {
	response, err := c.WithRawResponse.Get(ctx, conversationId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Stream the conversation's recording.
func (c *Client) GetRecording(ctx context.Context, conversationId string, request *reception.GetRecordingConversationsRequest, opts ...option.RequestOption) (io.Reader, error) {
	response, err := c.WithRawResponse.GetRecording(ctx, conversationId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
