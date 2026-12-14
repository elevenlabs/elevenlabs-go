package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestReceptionGrantReasonVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant ReceptionGrantReason
		wire    string
	}
	cases := []enumCase{
		{variant: ReceptionGrantReasonNewSubscription, wire: "\"new_subscription\""},
		{variant: ReceptionGrantReasonRenewal, wire: "\"renewal\""},
		{variant: ReceptionGrantReasonTierChange, wire: "\"tier_change\""},
		{variant: ReceptionGrantReasonAnnualRefresh, wire: "\"annual_refresh\""},
		{variant: ReceptionGrantReasonTrial, wire: "\"trial\""},
		{variant: ReceptionGrantReasonAdmin, wire: "\"admin\""},
		{variant: ReceptionGrantReasonSubscriptionEnded, wire: "\"subscription_ended\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded ReceptionGrantReason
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
