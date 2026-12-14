package outboundcampaigns

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAddLeadsRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "recipients": [
    {
      "phone_number": "value",
      "phone_numbers": [
        "value"
      ],
      "whatsapp_user_id": "value",
      "id": "value",
      "timezone_override": "value",
      "conversation_initiation_client_data": {
        "conversation_config_override": {
          "asr": {
            "keywords": [
              "value"
            ]
          },
          "turn": {
            "soft_timeout_config": {
              "message": "value",
              "additional_soft_timeout_messages": [
                "value"
              ]
            },
            "noisy_environment_message": "value"
          },
          "tts": {
            "model_id": "eleven_turbo_v2",
            "voice_id": "value",
            "supported_voices": [
              {
                "label": "value",
                "voice_id": "value",
                "description": "value",
                "language": "value",
                "model_family": "turbo",
                "optimize_streaming_latency": 123,
                "stability": 0.5,
                "speed": 1.2,
                "similarity_boost": 0.5,
                "clone_strength": 0.5,
                "gain_db": 9.99
              }
            ],
            "stability": 9.99,
            "speed": 9.99,
            "similarity_boost": 9.99,
            "clone_strength": 9.99,
            "gain_db": 9.99,
            "pronunciation_dictionary_locators": [
              {
                "pronunciation_dictionary_id": "value",
                "version_id": "value"
              }
            ]
          },
          "conversation": {
            "text_only": true,
            "max_duration_seconds": 123
          },
          "agent": {
            "first_message": "value",
            "language": "value",
            "max_conversation_duration_message": "value",
            "prompt": {
              "prompt": "value",
              "llm": "gpt-4o-mini",
              "reasoning_effort": "none",
              "tool_ids": [
                "value"
              ],
              "tool_ids_strict": true,
              "native_mcp_server_ids": [
                "value"
              ],
              "knowledge_base": [
                {
                  "type": "file",
                  "name": "value",
                  "id": "value",
                  "usage_mode": "prompt"
                }
              ]
            }
          }
        },
        "custom_llm_extra_body": {
          "key": {}
        },
        "user_id": "value",
        "source_info": {
          "source": "unknown",
          "version": "value"
        },
        "branch_id": "value",
        "environment": "value",
        "starting_workflow_node_id": "value",
        "procedure_ids": [
          "value"
        ],
        "start_procedure_ids": [
          "value"
        ],
        "dynamic_variables": {
          "key": {}
        }
      }
    }
  ]
}`
	assertRoundTrip(t, wire, new(AddLeadsRequest))
}

func TestListLeadsRequestStatusVariantsRoundTrip(t *testing.T) {
	t.Parallel()
	type enumCase struct {
		variant ListLeadsRequestStatus
		wire    string
	}
	cases := []enumCase{
		{variant: ListLeadsRequestStatusInProgress, wire: "\"in_progress\""},
		{variant: ListLeadsRequestStatusFinished, wire: "\"finished\""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()
			encoded, err := json.Marshal(tc.variant)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded ListLeadsRequestStatus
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
