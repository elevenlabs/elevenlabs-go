package tags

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

// List active ticket tags for the workspace, newest first. Requires support read permission.
func (c *Client) List(ctx context.Context, request *customersupport.ListTagsRequest, opts ...option.RequestOption) (*types.PaginatedResultTicketTagResponse, error) {
	response, err := c.WithRawResponse.List(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Create a ticket tag for the workspace. Requires support write permission.
func (c *Client) Create(ctx context.Context, request *customersupport.CreateTicketTagRequest, opts ...option.RequestOption) (*types.TicketTagResponse, error) {
	response, err := c.WithRawResponse.Create(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Update a ticket tag. Requires support write permission.
func (c *Client) Update(ctx context.Context, tagId string, request *customersupport.UpdateTicketTagRequest, opts ...option.RequestOption) (*types.TicketTagResponse, error) {
	response, err := c.WithRawResponse.Update(ctx, tagId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
