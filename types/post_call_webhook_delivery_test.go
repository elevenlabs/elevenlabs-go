package types

import (
	"testing"
)

func TestPostCallWebhookDeliveryRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "status": "delivered",
  "reason": "not_configured",
  "http_status_code": 123,
  "webhook_id": "value",
  "attempts": 123,
  "updated_at_unix_secs": 123
}`
	assertRoundTrip(t, wire, new(PostCallWebhookDelivery))
}
