package reception

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestResellerWelcomeCopyRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "details_table": [
    {
      "label": [
        {
          "type": "text",
          "value": "value"
        }
      ],
      "value": [
        {
          "type": "text",
          "value": "value"
        }
      ]
    }
  ],
  "subject": [
    {
      "type": "text",
      "value": "value"
    }
  ],
  "heading": [
    {
      "type": "text",
      "value": "value"
    }
  ],
  "greeting": [
    {
      "type": "text",
      "value": "value"
    }
  ],
  "intro": [
    {
      "type": "text",
      "value": "value"
    }
  ],
  "body": [
    {
      "type": "text",
      "value": "value"
    }
  ],
  "cta_label": [
    {
      "type": "text",
      "value": "value"
    }
  ],
  "closing": [
    {
      "type": "text",
      "value": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequest))
}

func TestResellerWelcomeCopyRequestSubjectItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequestSubjectItem))
}

func TestResellerWelcomeCopyRequestHeadingItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequestHeadingItem))
}

func TestResellerWelcomeCopyRequestGreetingItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequestGreetingItem))
}

func TestResellerWelcomeCopyRequestIntroItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequestIntroItem))
}

func TestResellerWelcomeCopyRequestBodyItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequestBodyItem))
}

func TestResellerWelcomeCopyRequestCtaLabelItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequestCtaLabelItem))
}

func TestResellerWelcomeCopyRequestClosingItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyRequestClosingItem))
}

func TestGetWelcomeEmailRequestLanguageVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant GetWelcomeEmailRequestLanguage
		wire    string
	}
	cases := []enumCase{
		{variant: GetWelcomeEmailRequestLanguageEn, wire: "\"en\""},
		{variant: GetWelcomeEmailRequestLanguagePtBr, wire: "\"pt-br\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded GetWelcomeEmailRequestLanguage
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

func TestUpdateWelcomeEmailRequestLanguageVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant UpdateWelcomeEmailRequestLanguage
		wire    string
	}
	cases := []enumCase{
		{variant: UpdateWelcomeEmailRequestLanguageEn, wire: "\"en\""},
		{variant: UpdateWelcomeEmailRequestLanguagePtBr, wire: "\"pt-br\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded UpdateWelcomeEmailRequestLanguage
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

func TestResetWelcomeEmailRequestLanguageVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant ResetWelcomeEmailRequestLanguage
		wire    string
	}
	cases := []enumCase{
		{variant: ResetWelcomeEmailRequestLanguageEn, wire: "\"en\""},
		{variant: ResetWelcomeEmailRequestLanguagePtBr, wire: "\"pt-br\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded ResetWelcomeEmailRequestLanguage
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
