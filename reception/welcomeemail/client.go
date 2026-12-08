package welcomeemail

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

// The welcome email sent to businesses you create for `language` (the current email language when left out), and whether it is the default
func (c *Client) Get(ctx context.Context, request *reception.GetWelcomeEmailRequest, opts ...option.RequestOption) (*types.ResellerWelcomeEmailResponse, error) {
	response, err := c.WithRawResponse.Get(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Replace the welcome email sent to businesses you create, for `language` (the current email language when left out). Each language keeps its own text.
func (c *Client) Update(ctx context.Context, request *reception.ResellerWelcomeCopyRequest, opts ...option.RequestOption) (*types.ResellerWelcomeEmailResponse, error) {
	response, err := c.WithRawResponse.Update(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Go back to the default welcome email for `language` (the current email language when left out)
func (c *Client) Reset(ctx context.Context, request *reception.ResetWelcomeEmailRequest, opts ...option.RequestOption) (*types.ResellerWelcomeEmailResponse, error) {
	response, err := c.WithRawResponse.Reset(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
