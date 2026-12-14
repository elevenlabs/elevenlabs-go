package customersupport

import (
	"testing"
)

func TestCreateTicketRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "requester": {
    "type": "user_id",
    "value": "value"
  },
  "author": {
    "type": "requester"
  },
  "subject": "value",
  "description": "value",
  "priority": "low",
  "deadline_at_unix_secs": 123,
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(CreateTicketRequest))
}

func TestCreateTicketRequestRequesterRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "user_id",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(CreateTicketRequestRequester))
}

func TestCreateTicketRequestAuthorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "requester"
}`
	assertRoundTrip(t, wire, new(CreateTicketRequestAuthor))
}

func TestCreateTicketRequestAssigneeRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value"
}`
	assertRoundTrip(t, wire, new(CreateTicketRequestAssignee))
}

func TestCreateTicketRequestSecondaryAssigneeRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value"
}`
	assertRoundTrip(t, wire, new(CreateTicketRequestSecondaryAssignee))
}

func TestCreateTicketMessageRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "author": {
    "type": "requester"
  },
  "body": "value",
  "visibility": "public",
  "status": "open"
}`
	assertRoundTrip(t, wire, new(CreateTicketMessageRequest))
}

func TestCreateTicketMessageRequestAuthorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "requester"
}`
	assertRoundTrip(t, wire, new(CreateTicketMessageRequestAuthor))
}

func TestUpdateTicketRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "archived": true,
  "subject": "value",
  "status": "open",
  "priority": "low",
  "deadline_at_unix_secs": 123,
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(UpdateTicketRequest))
}

func TestUpdateTicketRequestAssigneeRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value"
}`
	assertRoundTrip(t, wire, new(UpdateTicketRequestAssignee))
}

func TestUpdateTicketRequestSecondaryAssigneeRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value"
}`
	assertRoundTrip(t, wire, new(UpdateTicketRequestSecondaryAssignee))
}
