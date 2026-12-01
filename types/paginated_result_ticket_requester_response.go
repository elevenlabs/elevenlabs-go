package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type PaginatedResultTicketRequesterResponse struct {
	Results         []*TicketRequesterResponse `json:"results" xml:"results" required:"true"`
	NextCursor      *string                    `json:"next_cursor" xml:"next_cursor" required:"true"`
	HasMore         *bool                      `json:"has_more,omitempty" xml:"has_more,omitempty"`
	extraProperties map[string]interface{}
}

func (p *PaginatedResultTicketRequesterResponse) GetResults() (value []*TicketRequesterResponse) {
	if p == nil {
		return
	}
	return p.Results
}

func (p *PaginatedResultTicketRequesterResponse) GetNextCursor() (value *string) {
	if p == nil {
		return
	}
	return p.NextCursor
}

func (p *PaginatedResultTicketRequesterResponse) GetHasMore() (value *bool) {
	if p == nil {
		return
	}
	return p.HasMore
}

func (p *PaginatedResultTicketRequesterResponse) SetResults(results []*TicketRequesterResponse) {
	p.Results = results
}

func (p *PaginatedResultTicketRequesterResponse) SetNextCursor(nextCursor *string) {
	p.NextCursor = nextCursor
}

func (p *PaginatedResultTicketRequesterResponse) SetHasMore(hasMore *bool) {
	p.HasMore = hasMore
}

func (p *PaginatedResultTicketRequesterResponse) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p PaginatedResultTicketRequesterResponse) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: PaginatedResultTicketRequesterResponse to string"
	}
	return string(jsonData)
}

func (p *PaginatedResultTicketRequesterResponse) UnmarshalJSON(data []byte) error {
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

func (p *PaginatedResultTicketRequesterResponse) MarshalJSON() ([]byte, error) {
	type embed PaginatedResultTicketRequesterResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
