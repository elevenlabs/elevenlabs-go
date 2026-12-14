package billingperiods

import (
	context "context"
	core "github.com/elevenlabs/elevenlabs-go/core"
	internal "github.com/elevenlabs/elevenlabs-go/internal"
	option "github.com/elevenlabs/elevenlabs-go/option"
	workspaces "github.com/elevenlabs/elevenlabs-go/reception/workspaces"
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

// Closed billing periods for each workspace attributed to the caller's reseller: the tier's allowance and what was used against it, as of the close. With cursor-based pagination over workspaces
func (c *Client) List(ctx context.Context, request *workspaces.ListBillingPeriodsRequest, opts ...option.RequestOption) (*types.ReceptionResellerWorkspacesBillingPeriodsResponse, error) {
	response, err := c.WithRawResponse.List(ctx, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Closed billing periods for one workspace
func (c *Client) Get(ctx context.Context, workspaceId string, request *workspaces.GetBillingPeriodsRequest, opts ...option.RequestOption) (*types.ReceptionResellerWorkspaceBillingPeriods, error) {
	response, err := c.WithRawResponse.Get(ctx, workspaceId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
