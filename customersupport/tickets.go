package customersupport

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	types "github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

type CreateTicketRequest struct {
	Requester          *CreateTicketRequestRequester         `json:"requester" xml:"requester" required:"true"`
	Author             *CreateTicketRequestAuthor            `json:"author" xml:"author" required:"true"`
	Subject            string                                `json:"subject" xml:"subject" required:"true"`
	Description        *string                               `json:"description,omitempty" xml:"description,omitempty"`
	Priority           *types.TicketPriority                 `json:"priority,omitempty" xml:"priority,omitempty"`
	DeadlineAtUnixSecs *int                                  `json:"deadline_at_unix_secs,omitempty" xml:"deadline_at_unix_secs,omitempty"`
	TagIds             []string                              `json:"tag_ids,omitempty" xml:"tag_ids,omitempty"`
	Assignee           *CreateTicketRequestAssignee          `json:"assignee,omitempty" xml:"assignee,omitempty"`
	SecondaryAssignee  *CreateTicketRequestSecondaryAssignee `json:"secondary_assignee,omitempty" xml:"secondary_assignee,omitempty"`
	Subscribers        []*types.TicketSubscriberRequest      `json:"subscribers,omitempty" xml:"subscribers,omitempty"`
}

func (c *CreateTicketRequest) GetRequester() (value *CreateTicketRequestRequester) {
	if c == nil {
		return
	}
	return c.Requester
}

func (c *CreateTicketRequest) GetAuthor() (value *CreateTicketRequestAuthor) {
	if c == nil {
		return
	}
	return c.Author
}

func (c *CreateTicketRequest) GetSubject() (value string) {
	if c == nil {
		return
	}
	return c.Subject
}

func (c *CreateTicketRequest) GetDescription() (value *string) {
	if c == nil {
		return
	}
	return c.Description
}

func (c *CreateTicketRequest) GetPriority() (value *types.TicketPriority) {
	if c == nil {
		return
	}
	return c.Priority
}

func (c *CreateTicketRequest) GetDeadlineAtUnixSecs() (value *int) {
	if c == nil {
		return
	}
	return c.DeadlineAtUnixSecs
}

func (c *CreateTicketRequest) GetTagIds() (value []string) {
	if c == nil {
		return
	}
	return c.TagIds
}

func (c *CreateTicketRequest) GetAssignee() (value *CreateTicketRequestAssignee) {
	if c == nil {
		return
	}
	return c.Assignee
}

func (c *CreateTicketRequest) GetSecondaryAssignee() (value *CreateTicketRequestSecondaryAssignee) {
	if c == nil {
		return
	}
	return c.SecondaryAssignee
}

func (c *CreateTicketRequest) GetSubscribers() (value []*types.TicketSubscriberRequest) {
	if c == nil {
		return
	}
	return c.Subscribers
}

func (c *CreateTicketRequest) SetRequester(requester *CreateTicketRequestRequester) {
	c.Requester = requester
}

func (c *CreateTicketRequest) SetAuthor(author *CreateTicketRequestAuthor) {
	c.Author = author
}

func (c *CreateTicketRequest) SetSubject(subject string) {
	c.Subject = subject
}

func (c *CreateTicketRequest) SetDescription(description *string) {
	c.Description = description
}

func (c *CreateTicketRequest) SetPriority(priority *types.TicketPriority) {
	c.Priority = priority
}

func (c *CreateTicketRequest) SetDeadlineAtUnixSecs(deadlineAtUnixSecs *int) {
	c.DeadlineAtUnixSecs = deadlineAtUnixSecs
}

func (c *CreateTicketRequest) SetTagIds(tagIds []string) {
	c.TagIds = tagIds
}

func (c *CreateTicketRequest) SetAssignee(assignee *CreateTicketRequestAssignee) {
	c.Assignee = assignee
}

func (c *CreateTicketRequest) SetSecondaryAssignee(secondaryAssignee *CreateTicketRequestSecondaryAssignee) {
	c.SecondaryAssignee = secondaryAssignee
}

func (c *CreateTicketRequest) SetSubscribers(subscribers []*types.TicketSubscriberRequest) {
	c.Subscribers = subscribers
}

func (c *CreateTicketRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateTicketRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateTicketRequest to string"
	}
	return string(jsonData)
}

func (c *CreateTicketRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}

func (c *CreateTicketRequest) MarshalJSON() ([]byte, error) {
	type embed CreateTicketRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}

type CreateTicketRequestRequester struct {
	Type   string
	Email  *types.TicketRequesterByEmailRequest
	Slack  *types.TicketRequesterBySlackRequest
	UserId *types.TicketRequesterByUserIdRequest
}

func (c *CreateTicketRequestRequester) GetEmail() *types.TicketRequesterByEmailRequest {
	if c == nil {
		return nil
	}
	if c.Email == nil {
		return nil
	}
	return c.Email
}

func (c *CreateTicketRequestRequester) GetSlack() *types.TicketRequesterBySlackRequest {
	if c == nil {
		return nil
	}
	if c.Slack == nil {
		return nil
	}
	return c.Slack
}

func (c *CreateTicketRequestRequester) GetUserId() *types.TicketRequesterByUserIdRequest {
	if c == nil {
		return nil
	}
	if c.UserId == nil {
		return nil
	}
	return c.UserId
}

func (c *CreateTicketRequestRequester) GetType() string {
	if c == nil {
		return ""
	}
	return c.Type
}

func (c *CreateTicketRequestRequester) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	c.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", c)
	}
	switch unmarshaler.Type {
	case "email":
		value := new(types.TicketRequesterByEmailRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.Email = value
	case "slack":
		value := new(types.TicketRequesterBySlackRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.Slack = value
	case "user_id":
		value := new(types.TicketRequesterByUserIdRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.UserId = value
	}
	return nil
}

func (c CreateTicketRequestRequester) MarshalJSON() ([]byte, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	if c.Email != nil {
		return internal.MarshalJSONWithDiscriminant(c.Email, "type", "email")
	}
	if c.Slack != nil {
		return internal.MarshalJSONWithDiscriminant(c.Slack, "type", "slack")
	}
	if c.UserId != nil {
		return internal.MarshalJSONWithDiscriminant(c.UserId, "type", "user_id")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", c)
}

type CreateTicketRequestRequesterVisitor interface {
	VisitEmail(*types.TicketRequesterByEmailRequest) error
	VisitSlack(*types.TicketRequesterBySlackRequest) error
	VisitUserId(*types.TicketRequesterByUserIdRequest) error
}

func (c *CreateTicketRequestRequester) Accept(visitor CreateTicketRequestRequesterVisitor) error {
	if c.Email != nil {
		return visitor.VisitEmail(c.Email)
	}
	if c.Slack != nil {
		return visitor.VisitSlack(c.Slack)
	}
	if c.UserId != nil {
		return visitor.VisitUserId(c.UserId)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", c)
}

func (c *CreateTicketRequestRequester) validate() error {
	if c == nil {
		return fmt.Errorf("type %T is nil", c)
	}
	var fields []string
	if c.Email != nil {
		fields = append(fields, "email")
	}
	if c.Slack != nil {
		fields = append(fields, "slack")
	}
	if c.UserId != nil {
		fields = append(fields, "user_id")
	}
	if len(fields) == 0 {
		if c.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", c, c.Type)
		}
		return fmt.Errorf("type %T is empty", c)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", c, fields)
	}
	if c.Type != "" {
		field := fields[0]
		if c.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				c,
				c.Type,
				c,
			)
		}
	}
	return nil
}

type CreateTicketRequestAuthor struct {
	Type       string
	HumanAgent *types.TicketHumanAgentAuthorRequest
	Requester  *types.TicketRequesterAuthorRequest
}

func (c *CreateTicketRequestAuthor) GetHumanAgent() *types.TicketHumanAgentAuthorRequest {
	if c == nil {
		return nil
	}
	if c.HumanAgent == nil {
		return nil
	}
	return c.HumanAgent
}

func (c *CreateTicketRequestAuthor) GetRequester() *types.TicketRequesterAuthorRequest {
	if c == nil {
		return nil
	}
	if c.Requester == nil {
		return nil
	}
	return c.Requester
}

func (c *CreateTicketRequestAuthor) GetType() string {
	if c == nil {
		return ""
	}
	return c.Type
}

func (c *CreateTicketRequestAuthor) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	c.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", c)
	}
	switch unmarshaler.Type {
	case "human_agent":
		value := new(types.TicketHumanAgentAuthorRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.HumanAgent = value
	case "requester":
		value := new(types.TicketRequesterAuthorRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.Requester = value
	}
	return nil
}

func (c CreateTicketRequestAuthor) MarshalJSON() ([]byte, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	if c.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(c.HumanAgent, "type", "human_agent")
	}
	if c.Requester != nil {
		return internal.MarshalJSONWithDiscriminant(c.Requester, "type", "requester")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", c)
}

type CreateTicketRequestAuthorVisitor interface {
	VisitHumanAgent(*types.TicketHumanAgentAuthorRequest) error
	VisitRequester(*types.TicketRequesterAuthorRequest) error
}

func (c *CreateTicketRequestAuthor) Accept(visitor CreateTicketRequestAuthorVisitor) error {
	if c.HumanAgent != nil {
		return visitor.VisitHumanAgent(c.HumanAgent)
	}
	if c.Requester != nil {
		return visitor.VisitRequester(c.Requester)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", c)
}

func (c *CreateTicketRequestAuthor) validate() error {
	if c == nil {
		return fmt.Errorf("type %T is nil", c)
	}
	var fields []string
	if c.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if c.Requester != nil {
		fields = append(fields, "requester")
	}
	if len(fields) == 0 {
		if c.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", c, c.Type)
		}
		return fmt.Errorf("type %T is empty", c)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", c, fields)
	}
	if c.Type != "" {
		field := fields[0]
		if c.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				c,
				c.Type,
				c,
			)
		}
	}
	return nil
}

type CreateTicketRequestAssignee struct {
	Type       string
	AiAgent    *types.TicketAiAgentAssigneeRequest
	HumanAgent *types.TicketHumanAgentAssigneeRequest
}

func (c *CreateTicketRequestAssignee) GetAiAgent() *types.TicketAiAgentAssigneeRequest {
	if c == nil {
		return nil
	}
	if c.AiAgent == nil {
		return nil
	}
	return c.AiAgent
}

func (c *CreateTicketRequestAssignee) GetHumanAgent() *types.TicketHumanAgentAssigneeRequest {
	if c == nil {
		return nil
	}
	if c.HumanAgent == nil {
		return nil
	}
	return c.HumanAgent
}

func (c *CreateTicketRequestAssignee) GetType() string {
	if c == nil {
		return ""
	}
	return c.Type
}

func (c *CreateTicketRequestAssignee) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	c.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", c)
	}
	switch unmarshaler.Type {
	case "ai_agent":
		value := new(types.TicketAiAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.AiAgent = value
	case "human_agent":
		value := new(types.TicketHumanAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.HumanAgent = value
	}
	return nil
}

func (c CreateTicketRequestAssignee) MarshalJSON() ([]byte, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	if c.AiAgent != nil {
		return internal.MarshalJSONWithDiscriminant(c.AiAgent, "type", "ai_agent")
	}
	if c.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(c.HumanAgent, "type", "human_agent")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", c)
}

type CreateTicketRequestAssigneeVisitor interface {
	VisitAiAgent(*types.TicketAiAgentAssigneeRequest) error
	VisitHumanAgent(*types.TicketHumanAgentAssigneeRequest) error
}

func (c *CreateTicketRequestAssignee) Accept(visitor CreateTicketRequestAssigneeVisitor) error {
	if c.AiAgent != nil {
		return visitor.VisitAiAgent(c.AiAgent)
	}
	if c.HumanAgent != nil {
		return visitor.VisitHumanAgent(c.HumanAgent)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", c)
}

func (c *CreateTicketRequestAssignee) validate() error {
	if c == nil {
		return fmt.Errorf("type %T is nil", c)
	}
	var fields []string
	if c.AiAgent != nil {
		fields = append(fields, "ai_agent")
	}
	if c.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if len(fields) == 0 {
		if c.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", c, c.Type)
		}
		return fmt.Errorf("type %T is empty", c)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", c, fields)
	}
	if c.Type != "" {
		field := fields[0]
		if c.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				c,
				c.Type,
				c,
			)
		}
	}
	return nil
}

type CreateTicketRequestSecondaryAssignee struct {
	Type       string
	AiAgent    *types.TicketAiAgentAssigneeRequest
	HumanAgent *types.TicketHumanAgentAssigneeRequest
}

func (c *CreateTicketRequestSecondaryAssignee) GetAiAgent() *types.TicketAiAgentAssigneeRequest {
	if c == nil {
		return nil
	}
	if c.AiAgent == nil {
		return nil
	}
	return c.AiAgent
}

func (c *CreateTicketRequestSecondaryAssignee) GetHumanAgent() *types.TicketHumanAgentAssigneeRequest {
	if c == nil {
		return nil
	}
	if c.HumanAgent == nil {
		return nil
	}
	return c.HumanAgent
}

func (c *CreateTicketRequestSecondaryAssignee) GetType() string {
	if c == nil {
		return ""
	}
	return c.Type
}

func (c *CreateTicketRequestSecondaryAssignee) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	c.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", c)
	}
	switch unmarshaler.Type {
	case "ai_agent":
		value := new(types.TicketAiAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.AiAgent = value
	case "human_agent":
		value := new(types.TicketHumanAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.HumanAgent = value
	}
	return nil
}

func (c CreateTicketRequestSecondaryAssignee) MarshalJSON() ([]byte, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	if c.AiAgent != nil {
		return internal.MarshalJSONWithDiscriminant(c.AiAgent, "type", "ai_agent")
	}
	if c.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(c.HumanAgent, "type", "human_agent")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", c)
}

type CreateTicketRequestSecondaryAssigneeVisitor interface {
	VisitAiAgent(*types.TicketAiAgentAssigneeRequest) error
	VisitHumanAgent(*types.TicketHumanAgentAssigneeRequest) error
}

func (c *CreateTicketRequestSecondaryAssignee) Accept(visitor CreateTicketRequestSecondaryAssigneeVisitor) error {
	if c.AiAgent != nil {
		return visitor.VisitAiAgent(c.AiAgent)
	}
	if c.HumanAgent != nil {
		return visitor.VisitHumanAgent(c.HumanAgent)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", c)
}

func (c *CreateTicketRequestSecondaryAssignee) validate() error {
	if c == nil {
		return fmt.Errorf("type %T is nil", c)
	}
	var fields []string
	if c.AiAgent != nil {
		fields = append(fields, "ai_agent")
	}
	if c.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if len(fields) == 0 {
		if c.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", c, c.Type)
		}
		return fmt.Errorf("type %T is empty", c)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", c, fields)
	}
	if c.Type != "" {
		field := fields[0]
		if c.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				c,
				c.Type,
				c,
			)
		}
	}
	return nil
}

type CreateTicketMessageRequest struct {
	TicketId   string                            `json:"-" url:"-"`
	Author     *CreateTicketMessageRequestAuthor `json:"author" xml:"author" required:"true"`
	Body       string                            `json:"body" xml:"body" required:"true" minLength:"1"`
	Visibility types.TicketEventVisibility       `json:"visibility" xml:"visibility" required:"true"`
	Status     *types.TicketStatus               `json:"status,omitempty" xml:"status,omitempty"`
}

func (c *CreateTicketMessageRequest) GetTicketId() (value string) {
	if c == nil {
		return
	}
	return c.TicketId
}

func (c *CreateTicketMessageRequest) GetAuthor() (value *CreateTicketMessageRequestAuthor) {
	if c == nil {
		return
	}
	return c.Author
}

func (c *CreateTicketMessageRequest) GetBody() (value string) {
	if c == nil {
		return
	}
	return c.Body
}

func (c *CreateTicketMessageRequest) GetVisibility() (value types.TicketEventVisibility) {
	if c == nil {
		return
	}
	return c.Visibility
}

func (c *CreateTicketMessageRequest) GetStatus() (value *types.TicketStatus) {
	if c == nil {
		return
	}
	return c.Status
}

func (c *CreateTicketMessageRequest) SetTicketId(ticketId string) {
	c.TicketId = ticketId
}

func (c *CreateTicketMessageRequest) SetAuthor(author *CreateTicketMessageRequestAuthor) {
	c.Author = author
}

func (c *CreateTicketMessageRequest) SetBody(body string) {
	c.Body = body
}

func (c *CreateTicketMessageRequest) SetVisibility(visibility types.TicketEventVisibility) {
	c.Visibility = visibility
}

func (c *CreateTicketMessageRequest) SetStatus(status *types.TicketStatus) {
	c.Status = status
}

func (c *CreateTicketMessageRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateTicketMessageRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateTicketMessageRequest to string"
	}
	return string(jsonData)
}

func (c *CreateTicketMessageRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}

func (c *CreateTicketMessageRequest) MarshalJSON() ([]byte, error) {
	type embed CreateTicketMessageRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}

type CreateTicketMessageRequestAuthor struct {
	Type       string
	HumanAgent *types.TicketHumanAgentAuthorRequest
	Requester  *types.TicketRequesterAuthorRequest
}

func (c *CreateTicketMessageRequestAuthor) GetHumanAgent() *types.TicketHumanAgentAuthorRequest {
	if c == nil {
		return nil
	}
	if c.HumanAgent == nil {
		return nil
	}
	return c.HumanAgent
}

func (c *CreateTicketMessageRequestAuthor) GetRequester() *types.TicketRequesterAuthorRequest {
	if c == nil {
		return nil
	}
	if c.Requester == nil {
		return nil
	}
	return c.Requester
}

func (c *CreateTicketMessageRequestAuthor) GetType() string {
	if c == nil {
		return ""
	}
	return c.Type
}

func (c *CreateTicketMessageRequestAuthor) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	c.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", c)
	}
	switch unmarshaler.Type {
	case "human_agent":
		value := new(types.TicketHumanAgentAuthorRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.HumanAgent = value
	case "requester":
		value := new(types.TicketRequesterAuthorRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		c.Requester = value
	}
	return nil
}

func (c CreateTicketMessageRequestAuthor) MarshalJSON() ([]byte, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	if c.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(c.HumanAgent, "type", "human_agent")
	}
	if c.Requester != nil {
		return internal.MarshalJSONWithDiscriminant(c.Requester, "type", "requester")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", c)
}

type CreateTicketMessageRequestAuthorVisitor interface {
	VisitHumanAgent(*types.TicketHumanAgentAuthorRequest) error
	VisitRequester(*types.TicketRequesterAuthorRequest) error
}

func (c *CreateTicketMessageRequestAuthor) Accept(visitor CreateTicketMessageRequestAuthorVisitor) error {
	if c.HumanAgent != nil {
		return visitor.VisitHumanAgent(c.HumanAgent)
	}
	if c.Requester != nil {
		return visitor.VisitRequester(c.Requester)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", c)
}

func (c *CreateTicketMessageRequestAuthor) validate() error {
	if c == nil {
		return fmt.Errorf("type %T is nil", c)
	}
	var fields []string
	if c.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if c.Requester != nil {
		fields = append(fields, "requester")
	}
	if len(fields) == 0 {
		if c.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", c, c.Type)
		}
		return fmt.Errorf("type %T is empty", c)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", c, fields)
	}
	if c.Type != "" {
		field := fields[0]
		if c.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				c,
				c.Type,
				c,
			)
		}
	}
	return nil
}

type UpdateTicketRequest struct {
	TicketId           string                                `json:"-" url:"-"`
	Archived           *bool                                 `json:"archived,omitempty" xml:"archived,omitempty"`
	Subject            *string                               `json:"subject,omitempty" xml:"subject,omitempty"`
	Status             *types.TicketStatus                   `json:"status,omitempty" xml:"status,omitempty"`
	Priority           *types.TicketPriority                 `json:"priority,omitempty" xml:"priority,omitempty"`
	DeadlineAtUnixSecs *int                                  `json:"deadline_at_unix_secs,omitempty" xml:"deadline_at_unix_secs,omitempty"`
	TagIds             []string                              `json:"tag_ids,omitempty" xml:"tag_ids,omitempty"`
	Assignee           *UpdateTicketRequestAssignee          `json:"assignee,omitempty" xml:"assignee,omitempty"`
	SecondaryAssignee  *UpdateTicketRequestSecondaryAssignee `json:"secondary_assignee,omitempty" xml:"secondary_assignee,omitempty"`
	Subscribers        []*types.TicketSubscriberRequest      `json:"subscribers,omitempty" xml:"subscribers,omitempty"`
}

func (u *UpdateTicketRequest) GetTicketId() (value string) {
	if u == nil {
		return
	}
	return u.TicketId
}

func (u *UpdateTicketRequest) GetArchived() (value *bool) {
	if u == nil {
		return
	}
	return u.Archived
}

func (u *UpdateTicketRequest) GetSubject() (value *string) {
	if u == nil {
		return
	}
	return u.Subject
}

func (u *UpdateTicketRequest) GetStatus() (value *types.TicketStatus) {
	if u == nil {
		return
	}
	return u.Status
}

func (u *UpdateTicketRequest) GetPriority() (value *types.TicketPriority) {
	if u == nil {
		return
	}
	return u.Priority
}

func (u *UpdateTicketRequest) GetDeadlineAtUnixSecs() (value *int) {
	if u == nil {
		return
	}
	return u.DeadlineAtUnixSecs
}

func (u *UpdateTicketRequest) GetTagIds() (value []string) {
	if u == nil {
		return
	}
	return u.TagIds
}

func (u *UpdateTicketRequest) GetAssignee() (value *UpdateTicketRequestAssignee) {
	if u == nil {
		return
	}
	return u.Assignee
}

func (u *UpdateTicketRequest) GetSecondaryAssignee() (value *UpdateTicketRequestSecondaryAssignee) {
	if u == nil {
		return
	}
	return u.SecondaryAssignee
}

func (u *UpdateTicketRequest) GetSubscribers() (value []*types.TicketSubscriberRequest) {
	if u == nil {
		return
	}
	return u.Subscribers
}

func (u *UpdateTicketRequest) SetTicketId(ticketId string) {
	u.TicketId = ticketId
}

func (u *UpdateTicketRequest) SetArchived(archived *bool) {
	u.Archived = archived
}

func (u *UpdateTicketRequest) SetSubject(subject *string) {
	u.Subject = subject
}

func (u *UpdateTicketRequest) SetStatus(status *types.TicketStatus) {
	u.Status = status
}

func (u *UpdateTicketRequest) SetPriority(priority *types.TicketPriority) {
	u.Priority = priority
}

func (u *UpdateTicketRequest) SetDeadlineAtUnixSecs(deadlineAtUnixSecs *int) {
	u.DeadlineAtUnixSecs = deadlineAtUnixSecs
}

func (u *UpdateTicketRequest) SetTagIds(tagIds []string) {
	u.TagIds = tagIds
}

func (u *UpdateTicketRequest) SetAssignee(assignee *UpdateTicketRequestAssignee) {
	u.Assignee = assignee
}

func (u *UpdateTicketRequest) SetSecondaryAssignee(secondaryAssignee *UpdateTicketRequestSecondaryAssignee) {
	u.SecondaryAssignee = secondaryAssignee
}

func (u *UpdateTicketRequest) SetSubscribers(subscribers []*types.TicketSubscriberRequest) {
	u.Subscribers = subscribers
}

func (u *UpdateTicketRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (u UpdateTicketRequest) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateTicketRequest to string"
	}
	return string(jsonData)
}

func (u *UpdateTicketRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, u)
}

func (u *UpdateTicketRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateTicketRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}

type UpdateTicketRequestAssignee struct {
	Type       string
	AiAgent    *types.TicketAiAgentAssigneeRequest
	HumanAgent *types.TicketHumanAgentAssigneeRequest
}

func (u *UpdateTicketRequestAssignee) GetAiAgent() *types.TicketAiAgentAssigneeRequest {
	if u == nil {
		return nil
	}
	if u.AiAgent == nil {
		return nil
	}
	return u.AiAgent
}

func (u *UpdateTicketRequestAssignee) GetHumanAgent() *types.TicketHumanAgentAssigneeRequest {
	if u == nil {
		return nil
	}
	if u.HumanAgent == nil {
		return nil
	}
	return u.HumanAgent
}

func (u *UpdateTicketRequestAssignee) GetType() string {
	if u == nil {
		return ""
	}
	return u.Type
}

func (u *UpdateTicketRequestAssignee) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	u.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", u)
	}
	switch unmarshaler.Type {
	case "ai_agent":
		value := new(types.TicketAiAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		u.AiAgent = value
	case "human_agent":
		value := new(types.TicketHumanAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		u.HumanAgent = value
	}
	return nil
}

func (u UpdateTicketRequestAssignee) MarshalJSON() ([]byte, error) {
	if err := u.validate(); err != nil {
		return nil, err
	}
	if u.AiAgent != nil {
		return internal.MarshalJSONWithDiscriminant(u.AiAgent, "type", "ai_agent")
	}
	if u.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(u.HumanAgent, "type", "human_agent")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", u)
}

type UpdateTicketRequestAssigneeVisitor interface {
	VisitAiAgent(*types.TicketAiAgentAssigneeRequest) error
	VisitHumanAgent(*types.TicketHumanAgentAssigneeRequest) error
}

func (u *UpdateTicketRequestAssignee) Accept(visitor UpdateTicketRequestAssigneeVisitor) error {
	if u.AiAgent != nil {
		return visitor.VisitAiAgent(u.AiAgent)
	}
	if u.HumanAgent != nil {
		return visitor.VisitHumanAgent(u.HumanAgent)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", u)
}

func (u *UpdateTicketRequestAssignee) validate() error {
	if u == nil {
		return fmt.Errorf("type %T is nil", u)
	}
	var fields []string
	if u.AiAgent != nil {
		fields = append(fields, "ai_agent")
	}
	if u.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if len(fields) == 0 {
		if u.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", u, u.Type)
		}
		return fmt.Errorf("type %T is empty", u)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", u, fields)
	}
	if u.Type != "" {
		field := fields[0]
		if u.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				u,
				u.Type,
				u,
			)
		}
	}
	return nil
}

type UpdateTicketRequestSecondaryAssignee struct {
	Type       string
	AiAgent    *types.TicketAiAgentAssigneeRequest
	HumanAgent *types.TicketHumanAgentAssigneeRequest
}

func (u *UpdateTicketRequestSecondaryAssignee) GetAiAgent() *types.TicketAiAgentAssigneeRequest {
	if u == nil {
		return nil
	}
	if u.AiAgent == nil {
		return nil
	}
	return u.AiAgent
}

func (u *UpdateTicketRequestSecondaryAssignee) GetHumanAgent() *types.TicketHumanAgentAssigneeRequest {
	if u == nil {
		return nil
	}
	if u.HumanAgent == nil {
		return nil
	}
	return u.HumanAgent
}

func (u *UpdateTicketRequestSecondaryAssignee) GetType() string {
	if u == nil {
		return ""
	}
	return u.Type
}

func (u *UpdateTicketRequestSecondaryAssignee) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	u.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", u)
	}
	switch unmarshaler.Type {
	case "ai_agent":
		value := new(types.TicketAiAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		u.AiAgent = value
	case "human_agent":
		value := new(types.TicketHumanAgentAssigneeRequest)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		u.HumanAgent = value
	}
	return nil
}

func (u UpdateTicketRequestSecondaryAssignee) MarshalJSON() ([]byte, error) {
	if err := u.validate(); err != nil {
		return nil, err
	}
	if u.AiAgent != nil {
		return internal.MarshalJSONWithDiscriminant(u.AiAgent, "type", "ai_agent")
	}
	if u.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(u.HumanAgent, "type", "human_agent")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", u)
}

type UpdateTicketRequestSecondaryAssigneeVisitor interface {
	VisitAiAgent(*types.TicketAiAgentAssigneeRequest) error
	VisitHumanAgent(*types.TicketHumanAgentAssigneeRequest) error
}

func (u *UpdateTicketRequestSecondaryAssignee) Accept(visitor UpdateTicketRequestSecondaryAssigneeVisitor) error {
	if u.AiAgent != nil {
		return visitor.VisitAiAgent(u.AiAgent)
	}
	if u.HumanAgent != nil {
		return visitor.VisitHumanAgent(u.HumanAgent)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", u)
}

func (u *UpdateTicketRequestSecondaryAssignee) validate() error {
	if u == nil {
		return fmt.Errorf("type %T is nil", u)
	}
	var fields []string
	if u.AiAgent != nil {
		fields = append(fields, "ai_agent")
	}
	if u.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if len(fields) == 0 {
		if u.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", u, u.Type)
		}
		return fmt.Errorf("type %T is empty", u)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", u, fields)
	}
	if u.Type != "" {
		field := fields[0]
		if u.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				u,
				u.Type,
				u,
			)
		}
	}
	return nil
}

var (
	listTicketsRequestFieldPageSize        = big.NewInt(1 << 0)
	listTicketsRequestFieldCursor          = big.NewInt(1 << 1)
	listTicketsRequestFieldSearch          = big.NewInt(1 << 2)
	listTicketsRequestFieldStatus          = big.NewInt(1 << 3)
	listTicketsRequestFieldPriority        = big.NewInt(1 << 4)
	listTicketsRequestFieldSlaStatus       = big.NewInt(1 << 5)
	listTicketsRequestFieldDeadlineStatus  = big.NewInt(1 << 6)
	listTicketsRequestFieldRequesterUserId = big.NewInt(1 << 7)
	listTicketsRequestFieldAssigneeId      = big.NewInt(1 << 8)
	listTicketsRequestFieldTagIds          = big.NewInt(1 << 9)
	listTicketsRequestFieldUnassigned      = big.NewInt(1 << 10)
	listTicketsRequestFieldSortBy          = big.NewInt(1 << 11)
	listTicketsRequestFieldSortDirection   = big.NewInt(1 << 12)
)

type ListTicketsRequest struct {
	PageSize        *int                          `json:"-" url:"page_size,omitempty"`
	Cursor          *string                       `json:"-" url:"cursor,omitempty"`
	Search          *string                       `json:"-" url:"search,omitempty"`
	Status          []*types.TicketStatus         `json:"-" url:"status,omitempty"`
	Priority        []*types.TicketPriority       `json:"-" url:"priority,omitempty"`
	SlaStatus       []*types.TicketSlaStatus      `json:"-" url:"sla_status,omitempty"`
	DeadlineStatus  []*types.TicketDeadlineStatus `json:"-" url:"deadline_status,omitempty"`
	RequesterUserId []*string                     `json:"-" url:"requester_user_id,omitempty"`
	AssigneeId      []*string                     `json:"-" url:"assignee_id,omitempty"`
	TagIds          []*string                     `json:"-" url:"tag_ids,omitempty"`
	Unassigned      *bool                         `json:"-" url:"unassigned,omitempty"`
	SortBy          *types.TicketSortBy           `json:"-" url:"sort_by,omitempty"`
	SortDirection   *types.SortDirection          `json:"-" url:"sort_direction,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListTicketsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listTicketsRequestFieldPageSize)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listTicketsRequestFieldCursor)
}

// SetSearch sets the Search field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetSearch(search *string) {
	l.Search = search
	l.require(listTicketsRequestFieldSearch)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetStatus(status []*types.TicketStatus) {
	l.Status = status
	l.require(listTicketsRequestFieldStatus)
}

// SetPriority sets the Priority field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetPriority(priority []*types.TicketPriority) {
	l.Priority = priority
	l.require(listTicketsRequestFieldPriority)
}

// SetSlaStatus sets the SlaStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetSlaStatus(slaStatus []*types.TicketSlaStatus) {
	l.SlaStatus = slaStatus
	l.require(listTicketsRequestFieldSlaStatus)
}

// SetDeadlineStatus sets the DeadlineStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetDeadlineStatus(deadlineStatus []*types.TicketDeadlineStatus) {
	l.DeadlineStatus = deadlineStatus
	l.require(listTicketsRequestFieldDeadlineStatus)
}

// SetRequesterUserId sets the RequesterUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetRequesterUserId(requesterUserId []*string) {
	l.RequesterUserId = requesterUserId
	l.require(listTicketsRequestFieldRequesterUserId)
}

// SetAssigneeId sets the AssigneeId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetAssigneeId(assigneeId []*string) {
	l.AssigneeId = assigneeId
	l.require(listTicketsRequestFieldAssigneeId)
}

// SetTagIds sets the TagIds field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetTagIds(tagIds []*string) {
	l.TagIds = tagIds
	l.require(listTicketsRequestFieldTagIds)
}

// SetUnassigned sets the Unassigned field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetUnassigned(unassigned *bool) {
	l.Unassigned = unassigned
	l.require(listTicketsRequestFieldUnassigned)
}

// SetSortBy sets the SortBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetSortBy(sortBy *types.TicketSortBy) {
	l.SortBy = sortBy
	l.require(listTicketsRequestFieldSortBy)
}

// SetSortDirection sets the SortDirection field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTicketsRequest) SetSortDirection(sortDirection *types.SortDirection) {
	l.SortDirection = sortDirection
	l.require(listTicketsRequestFieldSortDirection)
}
