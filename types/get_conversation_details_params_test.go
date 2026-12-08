package types

import (
	"testing"
)

func TestGetConversationDetailsParamsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "smb_tool_type": "get_conversation_details"
}`
	assertRoundTrip(t, wire, new(GetConversationDetailsParams))
}
