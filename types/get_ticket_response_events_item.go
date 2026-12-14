package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type GetTicketResponseEventsItem struct {
	Type                     string
	AssigneeChanged          *TicketAssigneeChangedEventResponse
	DeadlineChanged          *TicketDeadlineChangedEventResponse
	Message                  *TicketMessageEventResponse
	PriorityChanged          *TicketPriorityChangedEventResponse
	SecondaryAssigneeChanged *TicketSecondaryAssigneeChangedEventResponse
	StatusChanged            *TicketStatusChangedEventResponse
	SubjectChanged           *TicketSubjectChangedEventResponse
	SubscribersChanged       *TicketSubscribersChangedEventResponse
	TagIdsChanged            *TicketTagIdsChangedEventResponse
	TicketArchived           *TicketArchivedEventResponse
	TicketCreated            *TicketCreatedEventResponse
	TicketDeleted            *TicketDeletedEventResponse
}

func (g *GetTicketResponseEventsItem) GetAssigneeChanged() *TicketAssigneeChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.AssigneeChanged == nil {
		return nil
	}
	return g.AssigneeChanged
}

func (g *GetTicketResponseEventsItem) GetDeadlineChanged() *TicketDeadlineChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.DeadlineChanged == nil {
		return nil
	}
	return g.DeadlineChanged
}

func (g *GetTicketResponseEventsItem) GetMessage() *TicketMessageEventResponse {
	if g == nil {
		return nil
	}
	if g.Message == nil {
		return nil
	}
	return g.Message
}

func (g *GetTicketResponseEventsItem) GetPriorityChanged() *TicketPriorityChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.PriorityChanged == nil {
		return nil
	}
	return g.PriorityChanged
}

func (g *GetTicketResponseEventsItem) GetSecondaryAssigneeChanged() *TicketSecondaryAssigneeChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.SecondaryAssigneeChanged == nil {
		return nil
	}
	return g.SecondaryAssigneeChanged
}

func (g *GetTicketResponseEventsItem) GetStatusChanged() *TicketStatusChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.StatusChanged == nil {
		return nil
	}
	return g.StatusChanged
}

func (g *GetTicketResponseEventsItem) GetSubjectChanged() *TicketSubjectChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.SubjectChanged == nil {
		return nil
	}
	return g.SubjectChanged
}

func (g *GetTicketResponseEventsItem) GetSubscribersChanged() *TicketSubscribersChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.SubscribersChanged == nil {
		return nil
	}
	return g.SubscribersChanged
}

func (g *GetTicketResponseEventsItem) GetTagIdsChanged() *TicketTagIdsChangedEventResponse {
	if g == nil {
		return nil
	}
	if g.TagIdsChanged == nil {
		return nil
	}
	return g.TagIdsChanged
}

func (g *GetTicketResponseEventsItem) GetTicketArchived() *TicketArchivedEventResponse {
	if g == nil {
		return nil
	}
	if g.TicketArchived == nil {
		return nil
	}
	return g.TicketArchived
}

func (g *GetTicketResponseEventsItem) GetTicketCreated() *TicketCreatedEventResponse {
	if g == nil {
		return nil
	}
	if g.TicketCreated == nil {
		return nil
	}
	return g.TicketCreated
}

func (g *GetTicketResponseEventsItem) GetTicketDeleted() *TicketDeletedEventResponse {
	if g == nil {
		return nil
	}
	if g.TicketDeleted == nil {
		return nil
	}
	return g.TicketDeleted
}

func (g *GetTicketResponseEventsItem) GetType() string {
	if g == nil {
		return ""
	}
	return g.Type
}

func (g *GetTicketResponseEventsItem) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	g.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", g)
	}
	switch unmarshaler.Type {
	case "assignee_changed":
		value := new(TicketAssigneeChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.AssigneeChanged = value
	case "deadline_changed":
		value := new(TicketDeadlineChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.DeadlineChanged = value
	case "message":
		value := new(TicketMessageEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.Message = value
	case "priority_changed":
		value := new(TicketPriorityChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.PriorityChanged = value
	case "secondary_assignee_changed":
		value := new(TicketSecondaryAssigneeChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.SecondaryAssigneeChanged = value
	case "status_changed":
		value := new(TicketStatusChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.StatusChanged = value
	case "subject_changed":
		value := new(TicketSubjectChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.SubjectChanged = value
	case "subscribers_changed":
		value := new(TicketSubscribersChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.SubscribersChanged = value
	case "tag_ids_changed":
		value := new(TicketTagIdsChangedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.TagIdsChanged = value
	case "ticket_archived":
		value := new(TicketArchivedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.TicketArchived = value
	case "ticket_created":
		value := new(TicketCreatedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.TicketCreated = value
	case "ticket_deleted":
		value := new(TicketDeletedEventResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.TicketDeleted = value
	}
	return nil
}

func (g GetTicketResponseEventsItem) MarshalJSON() ([]byte, error) {
	if err := g.validate(); err != nil {
		return nil, err
	}
	if g.AssigneeChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.AssigneeChanged, "type", "assignee_changed")
	}
	if g.DeadlineChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.DeadlineChanged, "type", "deadline_changed")
	}
	if g.Message != nil {
		return internal.MarshalJSONWithDiscriminant(g.Message, "type", "message")
	}
	if g.PriorityChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.PriorityChanged, "type", "priority_changed")
	}
	if g.SecondaryAssigneeChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.SecondaryAssigneeChanged, "type", "secondary_assignee_changed")
	}
	if g.StatusChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.StatusChanged, "type", "status_changed")
	}
	if g.SubjectChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.SubjectChanged, "type", "subject_changed")
	}
	if g.SubscribersChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.SubscribersChanged, "type", "subscribers_changed")
	}
	if g.TagIdsChanged != nil {
		return internal.MarshalJSONWithDiscriminant(g.TagIdsChanged, "type", "tag_ids_changed")
	}
	if g.TicketArchived != nil {
		return internal.MarshalJSONWithDiscriminant(g.TicketArchived, "type", "ticket_archived")
	}
	if g.TicketCreated != nil {
		return internal.MarshalJSONWithDiscriminant(g.TicketCreated, "type", "ticket_created")
	}
	if g.TicketDeleted != nil {
		return internal.MarshalJSONWithDiscriminant(g.TicketDeleted, "type", "ticket_deleted")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", g)
}

type GetTicketResponseEventsItemVisitor interface {
	VisitAssigneeChanged(*TicketAssigneeChangedEventResponse) error
	VisitDeadlineChanged(*TicketDeadlineChangedEventResponse) error
	VisitMessage(*TicketMessageEventResponse) error
	VisitPriorityChanged(*TicketPriorityChangedEventResponse) error
	VisitSecondaryAssigneeChanged(*TicketSecondaryAssigneeChangedEventResponse) error
	VisitStatusChanged(*TicketStatusChangedEventResponse) error
	VisitSubjectChanged(*TicketSubjectChangedEventResponse) error
	VisitSubscribersChanged(*TicketSubscribersChangedEventResponse) error
	VisitTagIdsChanged(*TicketTagIdsChangedEventResponse) error
	VisitTicketArchived(*TicketArchivedEventResponse) error
	VisitTicketCreated(*TicketCreatedEventResponse) error
	VisitTicketDeleted(*TicketDeletedEventResponse) error
}

func (g *GetTicketResponseEventsItem) Accept(visitor GetTicketResponseEventsItemVisitor) error {
	if g.AssigneeChanged != nil {
		return visitor.VisitAssigneeChanged(g.AssigneeChanged)
	}
	if g.DeadlineChanged != nil {
		return visitor.VisitDeadlineChanged(g.DeadlineChanged)
	}
	if g.Message != nil {
		return visitor.VisitMessage(g.Message)
	}
	if g.PriorityChanged != nil {
		return visitor.VisitPriorityChanged(g.PriorityChanged)
	}
	if g.SecondaryAssigneeChanged != nil {
		return visitor.VisitSecondaryAssigneeChanged(g.SecondaryAssigneeChanged)
	}
	if g.StatusChanged != nil {
		return visitor.VisitStatusChanged(g.StatusChanged)
	}
	if g.SubjectChanged != nil {
		return visitor.VisitSubjectChanged(g.SubjectChanged)
	}
	if g.SubscribersChanged != nil {
		return visitor.VisitSubscribersChanged(g.SubscribersChanged)
	}
	if g.TagIdsChanged != nil {
		return visitor.VisitTagIdsChanged(g.TagIdsChanged)
	}
	if g.TicketArchived != nil {
		return visitor.VisitTicketArchived(g.TicketArchived)
	}
	if g.TicketCreated != nil {
		return visitor.VisitTicketCreated(g.TicketCreated)
	}
	if g.TicketDeleted != nil {
		return visitor.VisitTicketDeleted(g.TicketDeleted)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", g)
}

func (g *GetTicketResponseEventsItem) validate() error {
	if g == nil {
		return fmt.Errorf("type %T is nil", g)
	}
	var fields []string
	if g.AssigneeChanged != nil {
		fields = append(fields, "assignee_changed")
	}
	if g.DeadlineChanged != nil {
		fields = append(fields, "deadline_changed")
	}
	if g.Message != nil {
		fields = append(fields, "message")
	}
	if g.PriorityChanged != nil {
		fields = append(fields, "priority_changed")
	}
	if g.SecondaryAssigneeChanged != nil {
		fields = append(fields, "secondary_assignee_changed")
	}
	if g.StatusChanged != nil {
		fields = append(fields, "status_changed")
	}
	if g.SubjectChanged != nil {
		fields = append(fields, "subject_changed")
	}
	if g.SubscribersChanged != nil {
		fields = append(fields, "subscribers_changed")
	}
	if g.TagIdsChanged != nil {
		fields = append(fields, "tag_ids_changed")
	}
	if g.TicketArchived != nil {
		fields = append(fields, "ticket_archived")
	}
	if g.TicketCreated != nil {
		fields = append(fields, "ticket_created")
	}
	if g.TicketDeleted != nil {
		fields = append(fields, "ticket_deleted")
	}
	if len(fields) == 0 {
		if g.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", g, g.Type)
		}
		return fmt.Errorf("type %T is empty", g)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", g, fields)
	}
	if g.Type != "" {
		field := fields[0]
		if g.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				g,
				g.Type,
				g,
			)
		}
	}
	return nil
}
