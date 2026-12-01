package types

import (
	"testing"
)

func TestPaginatedResultTicketTagResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "results": [
    {
      "id": "value",
      "name": "value",
      "archived": true
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`
	assertRoundTrip(t, wire, new(PaginatedResultTicketTagResponse))
}
