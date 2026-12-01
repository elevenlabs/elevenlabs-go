package tickets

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

// List tickets
func (c *Client) List(ctx context.Context, request *customersupport.ListTicketsRequest, opts ...option.RequestOption) (*types.PaginatedResultTicketListItemResponse, error) {
	response, err := c.WithRawResponse.List(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Create ticket
func (c *Client) Create(ctx context.Context, request *customersupport.CreateTicketRequest, opts ...option.RequestOption) (*types.GetTicketResponse, error) {
	response, err := c.WithRawResponse.Create(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Create ticket message
func (c *Client) CreateMessage(ctx context.Context, ticketId string, request *customersupport.CreateTicketMessageRequest, opts ...option.RequestOption) (*types.CreateTicketMessageResponse, error) {
	response, err := c.WithRawResponse.CreateMessage(ctx, ticketId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Get ticket
func (c *Client) Get(ctx context.Context, ticketId string, opts ...option.RequestOption) (*types.GetTicketResponse, error) {
	response, err := c.WithRawResponse.Get(ctx, ticketId, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Update ticket
func (c *Client) Update(ctx context.Context, ticketId string, request *customersupport.UpdateTicketRequest, opts ...option.RequestOption) (*types.GetTicketResponse, error) {
	response, err := c.WithRawResponse.Update(ctx, ticketId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Delete ticket
func (c *Client) Delete(ctx context.Context, ticketId string, opts ...option.RequestOption) error {
	_, err := c.WithRawResponse.Delete(ctx, ticketId, opts...)
	return err
}
