package client

import (
	context "context"
	option "github.com/elevenlabs/elevenlabs-go/option"
	types "github.com/elevenlabs/elevenlabs-go/types"
)

func (c *Client) DeleteV1SupportTicketsByTicketId(ctx context.Context, request *types.DeleteV1SupportTicketsByTicketIdRequest, opts ...option.RequestOption) error {
	_, err := c.WithRawResponse.DeleteV1SupportTicketsByTicketId(ctx, request, opts...)
	return err
}
