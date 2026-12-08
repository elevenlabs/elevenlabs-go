package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionResellerWorkspaceTeamResponse struct {
	Members        []*ReceptionTeamMemberResponse `json:"members" xml:"members" required:"true"`
	Invites        []*ReceptionTeamInviteResponse `json:"invites" xml:"invites" required:"true"`
	MaxTeamMembers int                            `json:"max_team_members" xml:"max_team_members" required:"true"`
	// Members plus pending invites, as the invite check counts them.
	SeatsUsed       int `json:"seats_used" xml:"seats_used" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionResellerWorkspaceTeamResponse) GetMembers() (value []*ReceptionTeamMemberResponse) {
	if r == nil {
		return
	}
	return r.Members
}

func (r *ReceptionResellerWorkspaceTeamResponse) GetInvites() (value []*ReceptionTeamInviteResponse) {
	if r == nil {
		return
	}
	return r.Invites
}

func (r *ReceptionResellerWorkspaceTeamResponse) GetMaxTeamMembers() (value int) {
	if r == nil {
		return
	}
	return r.MaxTeamMembers
}

func (r *ReceptionResellerWorkspaceTeamResponse) GetSeatsUsed() (value int) {
	if r == nil {
		return
	}
	return r.SeatsUsed
}

func (r *ReceptionResellerWorkspaceTeamResponse) SetMembers(members []*ReceptionTeamMemberResponse) {
	r.Members = members
}

func (r *ReceptionResellerWorkspaceTeamResponse) SetInvites(invites []*ReceptionTeamInviteResponse) {
	r.Invites = invites
}

func (r *ReceptionResellerWorkspaceTeamResponse) SetMaxTeamMembers(maxTeamMembers int) {
	r.MaxTeamMembers = maxTeamMembers
}

func (r *ReceptionResellerWorkspaceTeamResponse) SetSeatsUsed(seatsUsed int) {
	r.SeatsUsed = seatsUsed
}

func (r *ReceptionResellerWorkspaceTeamResponse) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionResellerWorkspaceTeamResponse) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionResellerWorkspaceTeamResponse to string"
	}
	return string(jsonData)
}

func (r *ReceptionResellerWorkspaceTeamResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ReceptionResellerWorkspaceTeamResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ReceptionResellerWorkspaceTeamResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionResellerWorkspaceTeamResponse) MarshalJSON() ([]byte, error) {
	type embed ReceptionResellerWorkspaceTeamResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
