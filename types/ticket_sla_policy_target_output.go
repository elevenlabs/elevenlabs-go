package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSlaPolicyTargetOutput struct {
	Metric          SlaMetric       `json:"metric" xml:"metric" required:"true"`
	Priority        *TicketPriority `json:"priority" xml:"priority" required:"true"`
	DurationSecs    int             `json:"duration_secs" xml:"duration_secs" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketSlaPolicyTargetOutput) GetMetric() (value SlaMetric) {
	if t == nil {
		return
	}
	return t.Metric
}

func (t *TicketSlaPolicyTargetOutput) GetPriority() (value *TicketPriority) {
	if t == nil {
		return
	}
	return t.Priority
}

func (t *TicketSlaPolicyTargetOutput) GetDurationSecs() (value int) {
	if t == nil {
		return
	}
	return t.DurationSecs
}

func (t *TicketSlaPolicyTargetOutput) SetMetric(metric SlaMetric) {
	t.Metric = metric
}

func (t *TicketSlaPolicyTargetOutput) SetPriority(priority *TicketPriority) {
	t.Priority = priority
}

func (t *TicketSlaPolicyTargetOutput) SetDurationSecs(durationSecs int) {
	t.DurationSecs = durationSecs
}

func (t *TicketSlaPolicyTargetOutput) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSlaPolicyTargetOutput) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSlaPolicyTargetOutput to string"
	}
	return string(jsonData)
}

func (t *TicketSlaPolicyTargetOutput) UnmarshalJSON(data []byte) error {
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

func (t *TicketSlaPolicyTargetOutput) MarshalJSON() ([]byte, error) {
	type embed TicketSlaPolicyTargetOutput
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
