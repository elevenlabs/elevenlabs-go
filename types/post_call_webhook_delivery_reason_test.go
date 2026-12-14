package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestPostCallWebhookDeliveryReasonVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant PostCallWebhookDeliveryReason
		wire    string
	}
	cases := []enumCase{
		{variant: PostCallWebhookDeliveryReasonNotConfigured, wire: "\"not_configured\""},
		{variant: PostCallWebhookDeliveryReasonWebhookDisabled, wire: "\"webhook_disabled\""},
		{variant: PostCallWebhookDeliveryReasonWebhookAutoDisabled, wire: "\"webhook_auto_disabled\""},
		{variant: PostCallWebhookDeliveryReasonWebhookNotFound, wire: "\"webhook_not_found\""},
		{variant: PostCallWebhookDeliveryReasonConfigurationError, wire: "\"configuration_error\""},
		{variant: PostCallWebhookDeliveryReasonRedactionFailed, wire: "\"redaction_failed\""},
		{variant: PostCallWebhookDeliveryReasonPersistentSession, wire: "\"persistent_session\""},
		{variant: PostCallWebhookDeliveryReasonNoAudio, wire: "\"no_audio\""},
		{variant: PostCallWebhookDeliveryReasonInternalError, wire: "\"internal_error\""},
		{variant: PostCallWebhookDeliveryReasonTimeout, wire: "\"timeout\""},
		{variant: PostCallWebhookDeliveryReasonConnectionError, wire: "\"connection_error\""},
		{variant: PostCallWebhookDeliveryReasonHttpError, wire: "\"http_error\""},
		{variant: PostCallWebhookDeliveryReasonRetryQueueFull, wire: "\"retry_queue_full\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded PostCallWebhookDeliveryReason
			if err := json.Unmarshal([]byte(tc.wire), &decoded); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if decoded != tc.variant {
				t.Fatalf("decoded mismatch: got %#v want %#v", decoded, tc.variant)
			}
			var want any
			var got any
			if err := json.Unmarshal([]byte(tc.wire), &want); err != nil {
				t.Fatalf("unmarshal want: %v", err)
			}
			if err := json.Unmarshal(encoded, &got); err != nil {
				t.Fatalf("unmarshal got: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round-trip mismatch\n got: %#v\nwant: %#v", got, want)
			}
		})
	}
}
