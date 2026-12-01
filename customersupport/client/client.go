package client

import (
	core "github.com/elevenlabs/elevenlabs-go/core"
	requesters "github.com/elevenlabs/elevenlabs-go/customersupport/requesters"
	slapolicies "github.com/elevenlabs/elevenlabs-go/customersupport/slapolicies"
	tags "github.com/elevenlabs/elevenlabs-go/customersupport/tags"
	tickets "github.com/elevenlabs/elevenlabs-go/customersupport/tickets"
	internal "github.com/elevenlabs/elevenlabs-go/internal"
)

type Client struct {
	Requesters  *requesters.Client
	Tags        *tags.Client
	SlaPolicies *slapolicies.Client
	Tickets     *tickets.Client

	options *core.RequestOptions
	baseURL string
	caller  *internal.Caller
}

func NewClient(options *core.RequestOptions) *Client {
	return &Client{
		Requesters:  requesters.NewClient(options),
		Tags:        tags.NewClient(options),
		SlaPolicies: slapolicies.NewClient(options),
		Tickets:     tickets.NewClient(options),
		options:     options,
		baseURL:     options.BaseURL,
		caller: internal.NewCaller(
			&internal.CallerParams{
				Client:         options.HTTPClient,
				MaxAttempts:    options.MaxAttempts,
				DisableRetries: options.DisableRetries,
			},
		),
	}
}
