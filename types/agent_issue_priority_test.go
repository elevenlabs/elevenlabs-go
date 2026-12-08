package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAgentIssuePriorityVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant AgentIssuePriority
		wire    string
	}
	cases := []enumCase{
		{variant: AgentIssuePriorityLow, wire: "\"low\""},
		{variant: AgentIssuePriorityMedium, wire: "\"medium\""},
		{variant: AgentIssuePriorityHigh, wire: "\"high\""},
		{variant: AgentIssuePriorityUrgent, wire: "\"urgent\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded AgentIssuePriority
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

func TestAgentIssuePriorityVariantsRoundTrip2(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant AgentIssuePriority
		wire    string
	}
	cases := []enumCase{
		{variant: AgentIssuePriorityLow, wire: "\"low\""},
		{variant: AgentIssuePriorityMedium, wire: "\"medium\""},
		{variant: AgentIssuePriorityHigh, wire: "\"high\""},
		{variant: AgentIssuePriorityUrgent, wire: "\"urgent\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded AgentIssuePriority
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
