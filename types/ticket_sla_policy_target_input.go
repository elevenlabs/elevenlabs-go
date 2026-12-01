package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSlaPolicyTargetInput struct {
	Metric          SlaMetric       `json:"metric" xml:"metric" required:"true"`
	Priority        *TicketPriority `json:"priority,omitempty" xml:"priority,omitempty"`
	DurationSecs    int             `json:"duration_secs" xml:"duration_secs" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketSlaPolicyTargetInput) GetMetric() (value SlaMetric) {
	if t == nil {
		return
	}
	return t.Metric
}

func (t *TicketSlaPolicyTargetInput) GetPriority() (value *TicketPriority) {
	if t == nil {
		return
	}
	return t.Priority
}

func (t *TicketSlaPolicyTargetInput) GetDurationSecs() (value int) {
	if t == nil {
		return
	}
	return t.DurationSecs
}

func (t *TicketSlaPolicyTargetInput) SetMetric(metric SlaMetric) {
	t.Metric = metric
}

func (t *TicketSlaPolicyTargetInput) SetPriority(priority *TicketPriority) {
	t.Priority = priority
}

func (t *TicketSlaPolicyTargetInput) SetDurationSecs(durationSecs int) {
	t.DurationSecs = durationSecs
}

func (t *TicketSlaPolicyTargetInput) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSlaPolicyTargetInput) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSlaPolicyTargetInput to string"
	}
	return string(jsonData)
}

func (t *TicketSlaPolicyTargetInput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketSlaPolicyTargetInput) MarshalJSON() ([]byte, error) {
	type embed TicketSlaPolicyTargetInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
