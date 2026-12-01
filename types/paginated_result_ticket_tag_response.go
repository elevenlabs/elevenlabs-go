package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type PaginatedResultTicketTagResponse struct {
	Results         []*TicketTagResponse `json:"results" xml:"results" required:"true"`
	NextCursor      *string              `json:"next_cursor" xml:"next_cursor" required:"true"`
	HasMore         *bool                `json:"has_more,omitempty" xml:"has_more,omitempty"`
	extraProperties map[string]interface{}
}

func (p *PaginatedResultTicketTagResponse) GetResults() (value []*TicketTagResponse) {
	if p == nil {
		return
	}
	return p.Results
}

func (p *PaginatedResultTicketTagResponse) GetNextCursor() (value *string) {
	if p == nil {
		return
	}
	return p.NextCursor
}

func (p *PaginatedResultTicketTagResponse) GetHasMore() (value *bool) {
	if p == nil {
		return
	}
	return p.HasMore
}

func (p *PaginatedResultTicketTagResponse) SetResults(results []*TicketTagResponse) {
	p.Results = results
}

func (p *PaginatedResultTicketTagResponse) SetNextCursor(nextCursor *string) {
	p.NextCursor = nextCursor
}

func (p *PaginatedResultTicketTagResponse) SetHasMore(hasMore *bool) {
	p.HasMore = hasMore
}

func (p *PaginatedResultTicketTagResponse) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p PaginatedResultTicketTagResponse) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: PaginatedResultTicketTagResponse to string"
	}
	return string(jsonData)
}

func (p *PaginatedResultTicketTagResponse) UnmarshalJSON(data []byte) error {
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

func (p *PaginatedResultTicketTagResponse) MarshalJSON() ([]byte, error) {
	type embed PaginatedResultTicketTagResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
