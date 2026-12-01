package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketListItemResponse struct {
	Id                 string                                   `json:"id" xml:"id" required:"true"`
	Subject            string                                   `json:"subject" xml:"subject" required:"true"`
	Status             TicketStatus                             `json:"status" xml:"status" required:"true"`
	Priority           *TicketPriority                          `json:"priority" xml:"priority" required:"true"`
	Requester          *TicketRequesterResponse                 `json:"requester" xml:"requester" required:"true"`
	Assignee           *TicketListItemResponseAssignee          `json:"assignee" xml:"assignee" required:"true"`
	SecondaryAssignee  *TicketListItemResponseSecondaryAssignee `json:"secondary_assignee" xml:"secondary_assignee" required:"true"`
	Subscribers        []*TicketSubscriberResponse              `json:"subscribers" xml:"subscribers" required:"true"`
	TagIds             []string                                 `json:"tag_ids" xml:"tag_ids" required:"true"`
	Sla                *TicketSlaSummaryResponse                `json:"sla" xml:"sla" required:"true"`
	DeadlineAtUnixSecs *int                                     `json:"deadline_at_unix_secs" xml:"deadline_at_unix_secs" required:"true"`
	CreatedAtUnixSecs  int                                      `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	UpdatedAtUnixSecs  int                                      `json:"updated_at_unix_secs" xml:"updated_at_unix_secs" required:"true"`
	extraProperties    map[string]interface{}
}

func (t *TicketListItemResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketListItemResponse) GetSubject() (value string) {
	if t == nil {
		return
	}
	return t.Subject
}

func (t *TicketListItemResponse) GetStatus() (value TicketStatus) {
	if t == nil {
		return
	}
	return t.Status
}

func (t *TicketListItemResponse) GetPriority() (value *TicketPriority) {
	if t == nil {
		return
	}
	return t.Priority
}

func (t *TicketListItemResponse) GetRequester() (value *TicketRequesterResponse) {
	if t == nil {
		return
	}
	return t.Requester
}

func (t *TicketListItemResponse) GetAssignee() (value *TicketListItemResponseAssignee) {
	if t == nil {
		return
	}
	return t.Assignee
}

func (t *TicketListItemResponse) GetSecondaryAssignee() (value *TicketListItemResponseSecondaryAssignee) {
	if t == nil {
		return
	}
	return t.SecondaryAssignee
}

func (t *TicketListItemResponse) GetSubscribers() (value []*TicketSubscriberResponse) {
	if t == nil {
		return
	}
	return t.Subscribers
}

func (t *TicketListItemResponse) GetTagIds() (value []string) {
	if t == nil {
		return
	}
	return t.TagIds
}

func (t *TicketListItemResponse) GetSla() (value *TicketSlaSummaryResponse) {
	if t == nil {
		return
	}
	return t.Sla
}

func (t *TicketListItemResponse) GetDeadlineAtUnixSecs() (value *int) {
	if t == nil {
		return
	}
	return t.DeadlineAtUnixSecs
}

func (t *TicketListItemResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketListItemResponse) GetUpdatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.UpdatedAtUnixSecs
}

func (t *TicketListItemResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketListItemResponse) SetSubject(subject string) {
	t.Subject = subject
}

func (t *TicketListItemResponse) SetStatus(status TicketStatus) {
	t.Status = status
}

func (t *TicketListItemResponse) SetPriority(priority *TicketPriority) {
	t.Priority = priority
}

func (t *TicketListItemResponse) SetRequester(requester *TicketRequesterResponse) {
	t.Requester = requester
}

func (t *TicketListItemResponse) SetAssignee(assignee *TicketListItemResponseAssignee) {
	t.Assignee = assignee
}

func (t *TicketListItemResponse) SetSecondaryAssignee(secondaryAssignee *TicketListItemResponseSecondaryAssignee) {
	t.SecondaryAssignee = secondaryAssignee
}

func (t *TicketListItemResponse) SetSubscribers(subscribers []*TicketSubscriberResponse) {
	t.Subscribers = subscribers
}

func (t *TicketListItemResponse) SetTagIds(tagIds []string) {
	t.TagIds = tagIds
}

func (t *TicketListItemResponse) SetSla(sla *TicketSlaSummaryResponse) {
	t.Sla = sla
}

func (t *TicketListItemResponse) SetDeadlineAtUnixSecs(deadlineAtUnixSecs *int) {
	t.DeadlineAtUnixSecs = deadlineAtUnixSecs
}

func (t *TicketListItemResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketListItemResponse) SetUpdatedAtUnixSecs(updatedAtUnixSecs int) {
	t.UpdatedAtUnixSecs = updatedAtUnixSecs
}

func (t *TicketListItemResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketListItemResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketListItemResponse to string"
	}
	return string(jsonData)
}

func (t *TicketListItemResponse) UnmarshalJSON(data []byte) error {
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

func (t *TicketListItemResponse) MarshalJSON() ([]byte, error) {
	type embed TicketListItemResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
