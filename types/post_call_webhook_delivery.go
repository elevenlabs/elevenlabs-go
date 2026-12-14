package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type PostCallWebhookDelivery struct {
	Status PostCallWebhookDeliveryStatus `json:"status" xml:"status" required:"true"`
	// Why the webhook was skipped or its last attempt failed.
	Reason *PostCallWebhookDeliveryReason `json:"reason" xml:"reason" required:"true"`
	// The status code the endpoint answered with.
	HttpStatusCode *int `json:"http_status_code" xml:"http_status_code" required:"true"`
	// The webhook the event is sent to; unset when none is configured.
	WebhookId *string `json:"webhook_id" xml:"webhook_id" required:"true"`
	// Number of the latest delivery attempt, including a retry skipped or failed before sending; 0 when the first attempt was skipped or failed before sending.
	Attempts int `json:"attempts" xml:"attempts" required:"true"`
	// When this status was recorded.
	UpdatedAtUnixSecs int `json:"updated_at_unix_secs" xml:"updated_at_unix_secs" required:"true"`
	extraProperties   map[string]interface{}
}

func (p *PostCallWebhookDelivery) GetStatus() (value PostCallWebhookDeliveryStatus) {
	if p == nil {
		return
	}
	return p.Status
}

func (p *PostCallWebhookDelivery) GetReason() (value *PostCallWebhookDeliveryReason) {
	if p == nil {
		return
	}
	return p.Reason
}

func (p *PostCallWebhookDelivery) GetHttpStatusCode() (value *int) {
	if p == nil {
		return
	}
	return p.HttpStatusCode
}

func (p *PostCallWebhookDelivery) GetWebhookId() (value *string) {
	if p == nil {
		return
	}
	return p.WebhookId
}

func (p *PostCallWebhookDelivery) GetAttempts() (value int) {
	if p == nil {
		return
	}
	return p.Attempts
}

func (p *PostCallWebhookDelivery) GetUpdatedAtUnixSecs() (value int) {
	if p == nil {
		return
	}
	return p.UpdatedAtUnixSecs
}

func (p *PostCallWebhookDelivery) SetStatus(status PostCallWebhookDeliveryStatus) {
	p.Status = status
}

func (p *PostCallWebhookDelivery) SetReason(reason *PostCallWebhookDeliveryReason) {
	p.Reason = reason
}

func (p *PostCallWebhookDelivery) SetHttpStatusCode(httpStatusCode *int) {
	p.HttpStatusCode = httpStatusCode
}

func (p *PostCallWebhookDelivery) SetWebhookId(webhookId *string) {
	p.WebhookId = webhookId
}

func (p *PostCallWebhookDelivery) SetAttempts(attempts int) {
	p.Attempts = attempts
}

func (p *PostCallWebhookDelivery) SetUpdatedAtUnixSecs(updatedAtUnixSecs int) {
	p.UpdatedAtUnixSecs = updatedAtUnixSecs
}

func (p *PostCallWebhookDelivery) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p PostCallWebhookDelivery) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: PostCallWebhookDelivery to string"
	}
	return string(jsonData)
}

func (p *PostCallWebhookDelivery) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, p); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	return nil
}

func (p *PostCallWebhookDelivery) MarshalJSON() ([]byte, error) {
	type embed PostCallWebhookDelivery
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
