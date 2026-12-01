package types

import (
	"testing"
)

func TestWorkspaceUserMemorySettingsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "retention_days": 123
}`
	assertRoundTrip(t, wire, new(WorkspaceUserMemorySettings))
}
