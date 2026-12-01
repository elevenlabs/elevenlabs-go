package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type SyncSlackRequestersResponse struct {
	CreatedCount    int `json:"created_count" xml:"created_count" required:"true"`
	ExistingCount   int `json:"existing_count" xml:"existing_count" required:"true"`
	SkippedCount    int `json:"skipped_count" xml:"skipped_count" required:"true"`
	extraProperties map[string]interface{}
}

func (s *SyncSlackRequestersResponse) GetCreatedCount() (value int) {
	if s == nil {
		return
	}
	return s.CreatedCount
}

func (s *SyncSlackRequestersResponse) GetExistingCount() (value int) {
	if s == nil {
		return
	}
	return s.ExistingCount
}

func (s *SyncSlackRequestersResponse) GetSkippedCount() (value int) {
	if s == nil {
		return
	}
	return s.SkippedCount
}

func (s *SyncSlackRequestersResponse) SetCreatedCount(createdCount int) {
	s.CreatedCount = createdCount
}

func (s *SyncSlackRequestersResponse) SetExistingCount(existingCount int) {
	s.ExistingCount = existingCount
}

func (s *SyncSlackRequestersResponse) SetSkippedCount(skippedCount int) {
	s.SkippedCount = skippedCount
}

func (s *SyncSlackRequestersResponse) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s SyncSlackRequestersResponse) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SyncSlackRequestersResponse to string"
	}
	return string(jsonData)
}

func (s *SyncSlackRequestersResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, s); err != nil {
		return err
	}
	type alias SyncSlackRequestersResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*s = SyncSlackRequestersResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *SyncSlackRequestersResponse) MarshalJSON() ([]byte, error) {
	type embed SyncSlackRequestersResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}
