package types

import (
	"testing"
)

func TestOAuth2PasswordGrantResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "name": "value",
  "auth_type": "oauth2_password_grant",
  "provider": "value",
  "token_url": "value",
  "username": "value",
  "credential_id": "value",
  "scopes": [
    "value"
  ],
  "id": "value",
  "used_by": {
    "tools": [
      {
        "id": "value",
        "name": "value",
        "type": "available",
        "created_at_unix_secs": 123,
        "access_level": "admin"
      }
    ],
    "mcp_servers": [
      {
        "id": "value",
        "name": "value",
        "type": "available",
        "created_at_unix_secs": 123,
        "access_level": "admin"
      }
    ],
    "integration_connections": [
      {
        "id": "value",
        "name": "value"
      }
    ],
    "environment_variables": [
      {
        "id": "value",
        "label": "value"
      }
    ]
  },
  "status": "active",
  "status_detail": "value",
  "status_updated_at": "value"
}`
	assertRoundTrip(t, wire, new(OAuth2PasswordGrantResponse))
}
