package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSlaSummaryResponse struct {
	Metric            SlaMetric `json:"metric" xml:"metric" required:"true"`
	DurationSecs      int       `json:"duration_secs" xml:"duration_secs" required:"true"`
	StartedAtUnixSecs int       `json:"started_at_unix_secs" xml:"started_at_unix_secs" required:"true"`
	DueAtUnixSecs     int       `json:"due_at_unix_secs" xml:"due_at_unix_secs" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketSlaSummaryResponse) GetMetric() (value SlaMetric) {
	if t == nil {
		return
	}
	return t.Metric
}

func (t *TicketSlaSummaryResponse) GetDurationSecs() (value int) {
	if t == nil {
		return
	}
	return t.DurationSecs
}

func (t *TicketSlaSummaryResponse) GetStartedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.StartedAtUnixSecs
}

func (t *TicketSlaSummaryResponse) GetDueAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.DueAtUnixSecs
}

func (t *TicketSlaSummaryResponse) SetMetric(metric SlaMetric) {
	t.Metric = metric
}

func (t *TicketSlaSummaryResponse) SetDurationSecs(durationSecs int) {
	t.DurationSecs = durationSecs
}

func (t *TicketSlaSummaryResponse) SetStartedAtUnixSecs(startedAtUnixSecs int) {
	t.StartedAtUnixSecs = startedAtUnixSecs
}

func (t *TicketSlaSummaryResponse) SetDueAtUnixSecs(dueAtUnixSecs int) {
	t.DueAtUnixSecs = dueAtUnixSecs
}

func (t *TicketSlaSummaryResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSlaSummaryResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSlaSummaryResponse to string"
	}
	return string(jsonData)
}

func (t *TicketSlaSummaryResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketSlaSummaryResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketSlaSummaryResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketSlaSummaryResponse) MarshalJSON() ([]byte, error) {
	type embed TicketSlaSummaryResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
