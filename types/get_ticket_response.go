package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type GetTicketResponse struct {
	Id                 string                              `json:"id" xml:"id" required:"true"`
	Subject            string                              `json:"subject" xml:"subject" required:"true"`
	Description        *string                             `json:"description" xml:"description" required:"true"`
	Status             TicketStatus                        `json:"status" xml:"status" required:"true"`
	Priority           *TicketPriority                     `json:"priority" xml:"priority" required:"true"`
	Requester          *TicketRequesterResponse            `json:"requester" xml:"requester" required:"true"`
	TagIds             []string                            `json:"tag_ids" xml:"tag_ids" required:"true"`
	Assignee           *GetTicketResponseAssignee          `json:"assignee" xml:"assignee" required:"true"`
	SecondaryAssignee  *GetTicketResponseSecondaryAssignee `json:"secondary_assignee" xml:"secondary_assignee" required:"true"`
	Subscribers        []*TicketSubscriberResponse         `json:"subscribers" xml:"subscribers" required:"true"`
	Sla                *TicketSlaSummaryResponse           `json:"sla" xml:"sla" required:"true"`
	DeadlineAtUnixSecs *int                                `json:"deadline_at_unix_secs" xml:"deadline_at_unix_secs" required:"true"`
	CreatedAtUnixSecs  int                                 `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	UpdatedAtUnixSecs  int                                 `json:"updated_at_unix_secs" xml:"updated_at_unix_secs" required:"true"`
	Events             []*GetTicketResponseEventsItem      `json:"events" xml:"events" required:"true"`
	extraProperties    map[string]interface{}
}

func (g *GetTicketResponse) GetId() (value string) {
	if g == nil {
		return
	}
	return g.Id
}

func (g *GetTicketResponse) GetSubject() (value string) {
	if g == nil {
		return
	}
	return g.Subject
}

func (g *GetTicketResponse) GetDescription() (value *string) {
	if g == nil {
		return
	}
	return g.Description
}

func (g *GetTicketResponse) GetStatus() (value TicketStatus) {
	if g == nil {
		return
	}
	return g.Status
}

func (g *GetTicketResponse) GetPriority() (value *TicketPriority) {
	if g == nil {
		return
	}
	return g.Priority
}

func (g *GetTicketResponse) GetRequester() (value *TicketRequesterResponse) {
	if g == nil {
		return
	}
	return g.Requester
}

func (g *GetTicketResponse) GetTagIds() (value []string) {
	if g == nil {
		return
	}
	return g.TagIds
}

func (g *GetTicketResponse) GetAssignee() (value *GetTicketResponseAssignee) {
	if g == nil {
		return
	}
	return g.Assignee
}

func (g *GetTicketResponse) GetSecondaryAssignee() (value *GetTicketResponseSecondaryAssignee) {
	if g == nil {
		return
	}
	return g.SecondaryAssignee
}

func (g *GetTicketResponse) GetSubscribers() (value []*TicketSubscriberResponse) {
	if g == nil {
		return
	}
	return g.Subscribers
}

func (g *GetTicketResponse) GetSla() (value *TicketSlaSummaryResponse) {
	if g == nil {
		return
	}
	return g.Sla
}

func (g *GetTicketResponse) GetDeadlineAtUnixSecs() (value *int) {
	if g == nil {
		return
	}
	return g.DeadlineAtUnixSecs
}

func (g *GetTicketResponse) GetCreatedAtUnixSecs() (value int) {
	if g == nil {
		return
	}
	return g.CreatedAtUnixSecs
}

func (g *GetTicketResponse) GetUpdatedAtUnixSecs() (value int) {
	if g == nil {
		return
	}
	return g.UpdatedAtUnixSecs
}

func (g *GetTicketResponse) GetEvents() (value []*GetTicketResponseEventsItem) {
	if g == nil {
		return
	}
	return g.Events
}

func (g *GetTicketResponse) SetId(id string) {
	g.Id = id
}

func (g *GetTicketResponse) SetSubject(subject string) {
	g.Subject = subject
}

func (g *GetTicketResponse) SetDescription(description *string) {
	g.Description = description
}

func (g *GetTicketResponse) SetStatus(status TicketStatus) {
	g.Status = status
}

func (g *GetTicketResponse) SetPriority(priority *TicketPriority) {
	g.Priority = priority
}

func (g *GetTicketResponse) SetRequester(requester *TicketRequesterResponse) {
	g.Requester = requester
}

func (g *GetTicketResponse) SetTagIds(tagIds []string) {
	g.TagIds = tagIds
}

func (g *GetTicketResponse) SetAssignee(assignee *GetTicketResponseAssignee) {
	g.Assignee = assignee
}

func (g *GetTicketResponse) SetSecondaryAssignee(secondaryAssignee *GetTicketResponseSecondaryAssignee) {
	g.SecondaryAssignee = secondaryAssignee
}

func (g *GetTicketResponse) SetSubscribers(subscribers []*TicketSubscriberResponse) {
	g.Subscribers = subscribers
}

func (g *GetTicketResponse) SetSla(sla *TicketSlaSummaryResponse) {
	g.Sla = sla
}

func (g *GetTicketResponse) SetDeadlineAtUnixSecs(deadlineAtUnixSecs *int) {
	g.DeadlineAtUnixSecs = deadlineAtUnixSecs
}

func (g *GetTicketResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	g.CreatedAtUnixSecs = createdAtUnixSecs
}

func (g *GetTicketResponse) SetUpdatedAtUnixSecs(updatedAtUnixSecs int) {
	g.UpdatedAtUnixSecs = updatedAtUnixSecs
}

func (g *GetTicketResponse) SetEvents(events []*GetTicketResponseEventsItem) {
	g.Events = events
}

func (g *GetTicketResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g GetTicketResponse) String() string {
	jsonData, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return "error converting struct: GetTicketResponse to string"
	}
	return string(jsonData)
}

func (g *GetTicketResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, g); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	return nil
}

func (g *GetTicketResponse) MarshalJSON() ([]byte, error) {
	type embed GetTicketResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	return json.Marshal(marshaler)
}
