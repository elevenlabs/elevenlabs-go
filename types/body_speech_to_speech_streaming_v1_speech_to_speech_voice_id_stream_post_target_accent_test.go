package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestBodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccent
		wire    string
	}
	cases := []enumCase{
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentAmerican, wire: "\"american\""},
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentBritish, wire: "\"british\""},
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentAustralian, wire: "\"australian\""},
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentCanadian, wire: "\"canadian\""},
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentIndian, wire: "\"indian\""},
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentNigerian, wire: "\"nigerian\""},
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentScottish, wire: "\"scottish\""},
		{variant: BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccentSouthAfrican, wire: "\"south_african\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded BodySpeechToSpeechStreamingV1SpeechToSpeechVoiceIdStreamPostTargetAccent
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
