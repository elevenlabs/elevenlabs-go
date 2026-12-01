package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type RenderedUserMemoryEntity struct {
	// ID of the entity, to delete it with everything known about it.
	Id string `json:"id" xml:"id" required:"true"`
	// e.g. `Piotr N`. The user themselves is `user`.
	Name string `json:"name" xml:"name" required:"true"`
	// e.g. `person`, `company`, `dog`.
	Type string `json:"type" xml:"type" required:"true"`
	// Whether this is the user themselves.
	IsUser bool `json:"is_user" xml:"is_user" required:"true"`
	// How the user relates to it, e.g. `colleague`.
	Relations []*RenderedUserMemoryFact `json:"relations" xml:"relations" required:"true"`
	// What holds about it until something replaces it.
	Facts []*RenderedUserMemoryFact `json:"facts" xml:"facts" required:"true"`
	// Things that happened once.
	Events          []*RenderedUserMemoryFact `json:"events" xml:"events" required:"true"`
	extraProperties map[string]interface{}
}

func (r *RenderedUserMemoryEntity) GetId() (value string) {
	if r == nil {
		return
	}
	return r.Id
}

func (r *RenderedUserMemoryEntity) GetName() (value string) {
	if r == nil {
		return
	}
	return r.Name
}

func (r *RenderedUserMemoryEntity) GetType() (value string) {
	if r == nil {
		return
	}
	return r.Type
}

func (r *RenderedUserMemoryEntity) GetIsUser() (value bool) {
	if r == nil {
		return
	}
	return r.IsUser
}

func (r *RenderedUserMemoryEntity) GetRelations() (value []*RenderedUserMemoryFact) {
	if r == nil {
		return
	}
	return r.Relations
}

func (r *RenderedUserMemoryEntity) GetFacts() (value []*RenderedUserMemoryFact) {
	if r == nil {
		return
	}
	return r.Facts
}

func (r *RenderedUserMemoryEntity) GetEvents() (value []*RenderedUserMemoryFact) {
	if r == nil {
		return
	}
	return r.Events
}

func (r *RenderedUserMemoryEntity) SetId(id string) {
	r.Id = id
}

func (r *RenderedUserMemoryEntity) SetName(name string) {
	r.Name = name
}

func (r *RenderedUserMemoryEntity) SetType(type_ string) {
	r.Type = type_
}

func (r *RenderedUserMemoryEntity) SetIsUser(isUser bool) {
	r.IsUser = isUser
}

func (r *RenderedUserMemoryEntity) SetRelations(relations []*RenderedUserMemoryFact) {
	r.Relations = relations
}

func (r *RenderedUserMemoryEntity) SetFacts(facts []*RenderedUserMemoryFact) {
	r.Facts = facts
}

func (r *RenderedUserMemoryEntity) SetEvents(events []*RenderedUserMemoryFact) {
	r.Events = events
}

func (r *RenderedUserMemoryEntity) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r RenderedUserMemoryEntity) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: RenderedUserMemoryEntity to string"
	}
	return string(jsonData)
}

func (r *RenderedUserMemoryEntity) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias RenderedUserMemoryEntity
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = RenderedUserMemoryEntity(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *RenderedUserMemoryEntity) MarshalJSON() ([]byte, error) {
	type embed RenderedUserMemoryEntity
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
