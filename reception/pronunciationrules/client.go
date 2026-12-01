package pronunciationrules

import (
	context "context"
	core "github.com/elevenlabs/elevenlabs-go/core"
	internal "github.com/elevenlabs/elevenlabs-go/internal"
	option "github.com/elevenlabs/elevenlabs-go/option"
	reception "github.com/elevenlabs/elevenlabs-go/reception"
	types "github.com/elevenlabs/elevenlabs-go/types"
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

// Get how the receptionists say this business's words on calls.
func (c *Client) Get(ctx context.Context, request *reception.GetPronunciationRulesRequest, opts ...option.RequestOption) (*types.ReceptionPronunciationRulesResponse, error) {
	response, err := c.WithRawResponse.Get(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Replace how the receptionists say this business's words on calls. Send the full list; an empty list clears the rules.
func (c *Client) Set(ctx context.Context, request *reception.ReceptionSetPronunciationRulesRequest, opts ...option.RequestOption) (*types.ReceptionPronunciationRulesResponse, error) {
	response, err := c.WithRawResponse.Set(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
