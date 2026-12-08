package team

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

// The workspace's members, pending invites and team cap.
func (c *Client) Get(ctx context.Context, workspaceId string, opts ...option.RequestOption) (*types.ReceptionResellerWorkspaceTeamResponse, error) {
	response, err := c.WithRawResponse.Get(ctx, workspaceId, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Email an invite to join the workspace, within the plan's team limit. Returns the updated team.
func (c *Client) Invite(ctx context.Context, workspaceId string, request *types.CreateTeamInviteRequest, opts ...option.RequestOption) (*types.ReceptionResellerWorkspaceTeamResponse, error) {
	response, err := c.WithRawResponse.Invite(ctx, workspaceId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Email a pending invite again. Returns the updated team.
func (c *Client) ResendInvite(ctx context.Context, workspaceId string, request *workspaces.BodySmbResellerResendWorkspaceInvite, opts ...option.RequestOption) (*types.ReceptionResellerWorkspaceTeamResponse, error) {
	response, err := c.WithRawResponse.ResendInvite(ctx, workspaceId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Cancel a pending invite, freeing its seat. Returns the updated team.
func (c *Client) RevokeInvite(ctx context.Context, workspaceId string, request *workspaces.BodySmbResellerRevokeWorkspaceInvite, opts ...option.RequestOption) (*types.ReceptionResellerWorkspaceTeamResponse, error) {
	response, err := c.WithRawResponse.RevokeInvite(ctx, workspaceId, request, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

// Remove a member from the workspace. Their seat goes to a suspended member, if any. Returns the updated team.
func (c *Client) RemoveMember(ctx context.Context, workspaceId string, userId string, opts ...option.RequestOption) (*types.ReceptionResellerWorkspaceTeamResponse, error) {
	response, err := c.WithRawResponse.RemoveMember(ctx, workspaceId, userId, opts...)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
