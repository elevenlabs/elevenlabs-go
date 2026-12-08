package bulkoperations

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

// The reseller's bulk operations, newest first, without their rows.
func (c *Client) List(ctx context.Context, request *reception.ListBulkOperationsRequest, opts ...option.RequestOption) (*types.BulkOperationsResponse, error) {
	response, err := c.WithRawResponse.List(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Run one operation over up to 250 rows. Every row is checked first; then the batch runs in the background. Poll it for each row's outcome. `provision_workspace` rows take the body of `POST /v1/reception/reseller/workspaces`, without `idempotency_key`.
func (c *Client) Create(ctx context.Context, request *reception.CreateBulkOperationRequest, opts ...option.RequestOption) (*types.BulkOperationResponse, error) {
	response, err := c.WithRawResponse.Create(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// A bulk operation's status and every row's outcome.
func (c *Client) Get(ctx context.Context, batchId string, opts ...option.RequestOption) (*types.BulkOperationResponse, error) {
	response, err := c.WithRawResponse.Get(ctx, batchId, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
