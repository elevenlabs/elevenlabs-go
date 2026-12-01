package requesters

import (
	context "context"
	core "github.com/elevenlabs/elevenlabs-go/core"
	customersupport "github.com/elevenlabs/elevenlabs-go/customersupport"
	internal "github.com/elevenlabs/elevenlabs-go/internal"
	option "github.com/elevenlabs/elevenlabs-go/option"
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

// List active Agents Users for the workspace as support requesters. Requires support read permission.
func (c *Client) List(ctx context.Context, request *customersupport.ListRequestersRequest, opts ...option.RequestOption) (*types.PaginatedResultTicketRequesterResponse, error) {
	response, err := c.WithRawResponse.List(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Import the members of a connected Slack workspace as support requesters. Requires support write permission.
func (c *Client) SyncSlack(ctx context.Context, request *customersupport.SyncSlackRequestersRequest, opts ...option.RequestOption) (*types.SyncSlackRequestersResponse, error) {
	response, err := c.WithRawResponse.SyncSlack(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
