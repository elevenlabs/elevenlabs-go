package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type PaginatedResultTicketSlaPolicyResponse struct {
	Results         []*TicketSlaPolicyResponse `json:"results" xml:"results" required:"true"`
	NextCursor      *string                    `json:"next_cursor" xml:"next_cursor" required:"true"`
	HasMore         *bool                      `json:"has_more,omitempty" xml:"has_more,omitempty"`
	extraProperties map[string]interface{}
}

func (p *PaginatedResultTicketSlaPolicyResponse) GetResults() (value []*TicketSlaPolicyResponse) {
	if p == nil {
		return
	}
	return p.Results
}

func (p *PaginatedResultTicketSlaPolicyResponse) GetNextCursor() (value *string) {
	if p == nil {
		return
	}
	return p.NextCursor
}

func (p *PaginatedResultTicketSlaPolicyResponse) GetHasMore() (value *bool) {
	if p == nil {
		return
	}
	return p.HasMore
}

func (p *PaginatedResultTicketSlaPolicyResponse) SetResults(results []*TicketSlaPolicyResponse) {
	p.Results = results
}

func (p *PaginatedResultTicketSlaPolicyResponse) SetNextCursor(nextCursor *string) {
	p.NextCursor = nextCursor
}

func (p *PaginatedResultTicketSlaPolicyResponse) SetHasMore(hasMore *bool) {
	p.HasMore = hasMore
}

func (p *PaginatedResultTicketSlaPolicyResponse) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p PaginatedResultTicketSlaPolicyResponse) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: PaginatedResultTicketSlaPolicyResponse to string"
	}
	return string(jsonData)
}

func (p *PaginatedResultTicketSlaPolicyResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, p); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	return nil
}

func (p *PaginatedResultTicketSlaPolicyResponse) MarshalJSON() ([]byte, error) {
	type embed PaginatedResultTicketSlaPolicyResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
