package types

import (
	"testing"
)

func TestPaginatedResultTicketRequesterResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "results": [
    {
      "id": "value",
      "first_name": "value",
      "last_name": "value",
      "full_name": "value",
      "email": "value"
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`
	assertRoundTrip(t, wire, new(PaginatedResultTicketRequesterResponse))
}
