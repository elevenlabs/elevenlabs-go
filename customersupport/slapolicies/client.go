package slapolicies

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

// List ticket SLA policies for the workspace, newest first.
func (c *Client) List(ctx context.Context, request *customersupport.ListSlaPoliciesRequest, opts ...option.RequestOption) (*types.PaginatedResultTicketSlaPolicyResponse, error) {
	response, err := c.WithRawResponse.List(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Create a ticket SLA policy for the workspace. Requires support write permission.
func (c *Client) Create(ctx context.Context, request *customersupport.CreateTicketSlaPolicyRequest, opts ...option.RequestOption) (*types.TicketSlaPolicyResponse, error) {
	response, err := c.WithRawResponse.Create(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Get a ticket SLA policy for the workspace.
func (c *Client) Get(ctx context.Context, policyId string, opts ...option.RequestOption) (*types.TicketSlaPolicyResponse, error) {
	response, err := c.WithRawResponse.Get(ctx, policyId, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Update a ticket SLA policy, including archiving or restoring it. Requires support write permission.
func (c *Client) Update(ctx context.Context, policyId string, request *customersupport.UpdateTicketSlaPolicyRequest, opts ...option.RequestOption) (*types.TicketSlaPolicyResponse, error) {
	response, err := c.WithRawResponse.Update(ctx, policyId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
