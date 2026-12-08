package emailbranding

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

// The language and colors of the emails sent for you
func (c *Client) Get(ctx context.Context, opts ...option.RequestOption) (*types.ResellerEmailBranding, error) {
	response, err := c.WithRawResponse.Get(ctx, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Update the language and colors of the emails sent for you. Fields left out keep their stored values; send null to clear a color. The support email has its own route (PUT /reseller/support-email). Refused while branding is off, when every email is Reception's, in English.
func (c *Client) Update(ctx context.Context, request *reception.ResellerEmailBrandingUpdate, opts ...option.RequestOption) (*types.ResellerEmailBranding, error) {
	response, err := c.WithRawResponse.Update(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
