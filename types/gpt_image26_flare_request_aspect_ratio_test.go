package types

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestGptImage26FlareRequestAspectRatioVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant GptImage26FlareRequestAspectRatio
		wire    string
	}
	cases := []enumCase{
		{variant: GptImage26FlareRequestAspectRatioAuto, wire: "\"auto\""},
		{variant: GptImage26FlareRequestAspectRatioOne1, wire: "\"1:1\""},
		{variant: GptImage26FlareRequestAspectRatioFour5, wire: "\"4:5\""},
		{variant: GptImage26FlareRequestAspectRatioFive4, wire: "\"5:4\""},
		{variant: GptImage26FlareRequestAspectRatioThree4, wire: "\"3:4\""},
		{variant: GptImage26FlareRequestAspectRatioFour3, wire: "\"4:3\""},
		{variant: GptImage26FlareRequestAspectRatioTwo3, wire: "\"2:3\""},
		{variant: GptImage26FlareRequestAspectRatioThree2, wire: "\"3:2\""},
		{variant: GptImage26FlareRequestAspectRatioOne2, wire: "\"1:2\""},
		{variant: GptImage26FlareRequestAspectRatioTwo1, wire: "\"2:1\""},
		{variant: GptImage26FlareRequestAspectRatioNine16, wire: "\"9:16\""},
		{variant: GptImage26FlareRequestAspectRatioOne69, wire: "\"16:9\""},
		{variant: GptImage26FlareRequestAspectRatioTwo19, wire: "\"21:9\""},
		{variant: GptImage26FlareRequestAspectRatioOne3, wire: "\"1:3\""},
		{variant: GptImage26FlareRequestAspectRatioThree1, wire: "\"3:1\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded GptImage26FlareRequestAspectRatio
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
