package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestTranscriptPlatformEventVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant TranscriptPlatformEvent
		wire    string
	}
	cases := []enumCase{
		{variant: TranscriptPlatformEventUserTurnTimeout, wire: "\"user_turn_timeout\""},
		{variant: TranscriptPlatformEventSkipTurnWaitElapsed, wire: "\"skip_turn_wait_elapsed\""},
		{variant: TranscriptPlatformEventTurnStopped, wire: "\"turn_stopped\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded TranscriptPlatformEvent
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

func TestTranscriptPlatformEventVariantsRoundTrip2(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant TranscriptPlatformEvent
		wire    string
	}
	cases := []enumCase{
		{variant: TranscriptPlatformEventUserTurnTimeout, wire: "\"user_turn_timeout\""},
		{variant: TranscriptPlatformEventSkipTurnWaitElapsed, wire: "\"skip_turn_wait_elapsed\""},
		{variant: TranscriptPlatformEventTurnStopped, wire: "\"turn_stopped\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded TranscriptPlatformEvent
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

func TestTranscriptPlatformEventVariantsRoundTrip3(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant TranscriptPlatformEvent
		wire    string
	}
	cases := []enumCase{
		{variant: TranscriptPlatformEventUserTurnTimeout, wire: "\"user_turn_timeout\""},
		{variant: TranscriptPlatformEventSkipTurnWaitElapsed, wire: "\"skip_turn_wait_elapsed\""},
		{variant: TranscriptPlatformEventTurnStopped, wire: "\"turn_stopped\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded TranscriptPlatformEvent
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
