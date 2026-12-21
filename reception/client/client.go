package client

import (
	core "github.com/elevenlabs/elevenlabs-go/core"
	internal "github.com/elevenlabs/elevenlabs-go/internal"
	assets "github.com/elevenlabs/elevenlabs-go/reception/assets"
	billing "github.com/elevenlabs/elevenlabs-go/reception/billing"
	bulkoperations "github.com/elevenlabs/elevenlabs-go/reception/bulkoperations"
	businessprofile "github.com/elevenlabs/elevenlabs-go/reception/businessprofile"
	conversations "github.com/elevenlabs/elevenlabs-go/reception/conversations"
	emailbranding "github.com/elevenlabs/elevenlabs-go/reception/emailbranding"
	holidays "github.com/elevenlabs/elevenlabs-go/reception/holidays"
	knowledgesources "github.com/elevenlabs/elevenlabs-go/reception/knowledgesources"
	locations "github.com/elevenlabs/elevenlabs-go/reception/locations"
	phonenumbers "github.com/elevenlabs/elevenlabs-go/reception/phonenumbers"
	productsclient "github.com/elevenlabs/elevenlabs-go/reception/products/client"
	pronunciationrules "github.com/elevenlabs/elevenlabs-go/reception/pronunciationrules"
	receptionistsclient "github.com/elevenlabs/elevenlabs-go/reception/receptionists/client"
	services "github.com/elevenlabs/elevenlabs-go/reception/services"
	staff "github.com/elevenlabs/elevenlabs-go/reception/staff"
	subscriptions "github.com/elevenlabs/elevenlabs-go/reception/subscriptions"
	teamclient "github.com/elevenlabs/elevenlabs-go/reception/team/client"
	tiers "github.com/elevenlabs/elevenlabs-go/reception/tiers"
	welcomeemail "github.com/elevenlabs/elevenlabs-go/reception/welcomeemail"
	workspacesclient "github.com/elevenlabs/elevenlabs-go/reception/workspaces/client"
)

type Client struct {
	Services           *services.Client
	Assets             *assets.Client
	Products           *productsclient.Client
	Staff              *staff.Client
	Receptionists      *receptionistsclient.Client
	PronunciationRules *pronunciationrules.Client
	PhoneNumbers       *phonenumbers.Client
	Holidays           *holidays.Client
	Locations          *locations.Client
	BusinessProfile    *businessprofile.Client
	KnowledgeSources   *knowledgesources.Client
	Workspaces         *workspacesclient.Client
	Subscriptions      *subscriptions.Client
	Tiers              *tiers.Client
	EmailBranding      *emailbranding.Client
	WelcomeEmail       *welcomeemail.Client
	Billing            *billing.Client
	BulkOperations     *bulkoperations.Client
	Team               *teamclient.Client
	Conversations      *conversations.Client

	options *core.RequestOptions
	baseURL string
	caller  *internal.Caller
}

func NewClient(options *core.RequestOptions) *Client {
	return &Client{
		Services:           services.NewClient(options),
		Assets:             assets.NewClient(options),
		Products:           productsclient.NewClient(options),
		Staff:              staff.NewClient(options),
		Receptionists:      receptionistsclient.NewClient(options),
		PronunciationRules: pronunciationrules.NewClient(options),
		PhoneNumbers:       phonenumbers.NewClient(options),
		Holidays:           holidays.NewClient(options),
		Locations:          locations.NewClient(options),
		BusinessProfile:    businessprofile.NewClient(options),
		KnowledgeSources:   knowledgesources.NewClient(options),
		Workspaces:         workspacesclient.NewClient(options),
		Subscriptions:      subscriptions.NewClient(options),
		Tiers:              tiers.NewClient(options),
		EmailBranding:      emailbranding.NewClient(options),
		WelcomeEmail:       welcomeemail.NewClient(options),
		Billing:            billing.NewClient(options),
		BulkOperations:     bulkoperations.NewClient(options),
		Team:               teamclient.NewClient(options),
		Conversations:      conversations.NewClient(options),
		options:            options,
		baseURL:            options.BaseURL,
		caller: internal.NewCaller(
			&internal.CallerParams{
				Client:         options.HTTPClient,
				MaxAttempts:    options.MaxAttempts,
				DisableRetries: options.DisableRetries,
			},
		),
	}
}
