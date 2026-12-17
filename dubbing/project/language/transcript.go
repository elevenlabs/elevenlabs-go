package language

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	"github.com/elevenlabs/elevenlabs-go/types"
)

// Edit several target translations at once, applied atomically (all succeed or none do).
type DubbingBulkTargetSegmentUpdateRequest struct {
	// Identifier of the language target.
	LanguageId string `json:"-" url:"-"`
	// Identifier of the dubbing project.
	ProjectId string `json:"-" url:"-"`
	// Map of segment ID to the translation edit to apply to that segment. At least one entry and at most 500.
	Segments map[string]*types.DubbingTargetSegmentUpdateRequest `json:"segments" required:"true"`
}

func (d *DubbingBulkTargetSegmentUpdateRequest) GetLanguageId() (value string) {
	if d == nil {
		return
	}
	return d.LanguageId
}

func (d *DubbingBulkTargetSegmentUpdateRequest) GetProjectId() (value string) {
	if d == nil {
		return
	}
	return d.ProjectId
}

func (d *DubbingBulkTargetSegmentUpdateRequest) GetSegments() (value map[string]*types.DubbingTargetSegmentUpdateRequest) {
	if d == nil {
		return
	}
	return d.Segments
}

func (d *DubbingBulkTargetSegmentUpdateRequest) SetLanguageId(languageId string) {
	d.LanguageId = languageId
}

func (d *DubbingBulkTargetSegmentUpdateRequest) SetProjectId(projectId string) {
	d.ProjectId = projectId
}

func (d *DubbingBulkTargetSegmentUpdateRequest) SetSegments(segments map[string]*types.DubbingTargetSegmentUpdateRequest) {
	d.Segments = segments
}

func (d *DubbingBulkTargetSegmentUpdateRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (d DubbingBulkTargetSegmentUpdateRequest) String() string {
	jsonData, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return "error converting struct: DubbingBulkTargetSegmentUpdateRequest to string"
	}
	return string(jsonData)
}

func (d *DubbingBulkTargetSegmentUpdateRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, d); err != nil {
		return err
	}
	type alias DubbingBulkTargetSegmentUpdateRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*d = DubbingBulkTargetSegmentUpdateRequest(tmp)
	return nil
}

func (d *DubbingBulkTargetSegmentUpdateRequest) MarshalJSON() ([]byte, error) {
	type embed DubbingBulkTargetSegmentUpdateRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*d),
	}
	return json.Marshal(marshaler)
}

type BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost struct {
	// Identifier of the language target.
	LanguageId string `json:"-" url:"-"`
	// Identifier of the dubbing project.
	ProjectId string `json:"-" url:"-"`
	// Segments to re-dub even though they have not been edited, for a fresh take. Billed like edited segments. Edited segments are re-dubbed either way.
	SegmentIds []string `json:"segment_ids,omitempty" xml:"segment_ids,omitempty" maxItems:"500"`
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) GetLanguageId() (value string) {
	if b == nil {
		return
	}
	return b.LanguageId
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) GetProjectId() (value string) {
	if b == nil {
		return
	}
	return b.ProjectId
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) GetSegmentIds() (value []string) {
	if b == nil {
		return
	}
	return b.SegmentIds
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) SetLanguageId(languageId string) {
	b.LanguageId = languageId
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) SetProjectId(projectId string) {
	b.ProjectId = projectId
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) SetSegmentIds(segmentIds []string) {
	b.SegmentIds = segmentIds
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost to string"
	}
	return string(jsonData)
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, b)
}

func (b *BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost) MarshalJSON() ([]byte, error) {
	type embed BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
