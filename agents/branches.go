package agents

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	"github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

type BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost struct {
	// The id of an agent. This is returned on agent creation.
	AgentId string `json:"-" url:"-"`
	// ID of the version to branch from
	ParentVersionId string `json:"parent_version_id" xml:"parent_version_id" required:"true"`
	// Name of the branch. It is unique within the agent.
	Name string `json:"name" xml:"name" required:"true" maxLength:"140"`
	// Description for the branch
	Description string `json:"description" xml:"description" required:"true" maxLength:"4096"`
	// Changes to apply to conversation config
	ConversationConfig map[string]any `json:"conversation_config,omitempty"`
	// Changes to apply to platform settings
	PlatformSettings map[string]any `json:"platform_settings,omitempty"`
	// Updated workflow definition
	Workflow *types.AgentWorkflowRequestModel `json:"workflow,omitempty" xml:"workflow,omitempty"`
	// When true, the new branch uses the caller's draft procedure set instead of the branch tip. Requires parent_version_id to be the branch tip.
	IncludeDraft *bool `json:"include_draft,omitempty" xml:"include_draft,omitempty"`
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetAgentId() (value string) {
	if b == nil {
		return
	}
	return b.AgentId
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetParentVersionId() (value string) {
	if b == nil {
		return
	}
	return b.ParentVersionId
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetName() (value string) {
	if b == nil {
		return
	}
	return b.Name
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetDescription() (value string) {
	if b == nil {
		return
	}
	return b.Description
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetConversationConfig() (value map[string]any) {
	if b == nil {
		return
	}
	return b.ConversationConfig
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetPlatformSettings() (value map[string]any) {
	if b == nil {
		return
	}
	return b.PlatformSettings
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetWorkflow() (value *types.AgentWorkflowRequestModel) {
	if b == nil {
		return
	}
	return b.Workflow
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetIncludeDraft() (value *bool) {
	if b == nil {
		return
	}
	return b.IncludeDraft
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetAgentId(agentId string) {
	b.AgentId = agentId
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetParentVersionId(parentVersionId string) {
	b.ParentVersionId = parentVersionId
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetName(name string) {
	b.Name = name
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetDescription(description string) {
	b.Description = description
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetConversationConfig(conversationConfig map[string]any) {
	b.ConversationConfig = conversationConfig
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetPlatformSettings(platformSettings map[string]any) {
	b.PlatformSettings = platformSettings
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetWorkflow(workflow *types.AgentWorkflowRequestModel) {
	b.Workflow = workflow
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) SetIncludeDraft(includeDraft *bool) {
	b.IncludeDraft = includeDraft
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost to string"
	}
	return string(jsonData)
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, b)
}

func (b *BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost) MarshalJSON() ([]byte, error) {
	type embed BodyCreateANewBranchV1ConvaiAgentsAgentIdBranchesPost
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}

type BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch struct {
	// Unique identifier for the branch.
	BranchId string `json:"-" url:"-"`
	// The id of an agent. This is returned on agent creation.
	AgentId string `json:"-" url:"-"`
	// New name for the branch. Must be unique within the agent.
	Name *string `json:"name,omitempty" xml:"name,omitempty" maxLength:"140" minLength:"1"`
	// New description for the branch. Pass an empty string to clear it.
	Description *string `json:"description,omitempty" xml:"description,omitempty" maxLength:"4096"`
	// Whether the branch should be archived
	IsArchived *bool `json:"is_archived,omitempty" xml:"is_archived,omitempty"`
	// The protection level for the branch
	ProtectionStatus *types.BranchProtectionStatus `json:"protection_status,omitempty" xml:"protection_status,omitempty"`
	// When true, rebase this branch automatically after each new version of the branch it is kept in sync with (`sync_branch_id`, main by default). Cannot be enabled on the main branch, or while this branch is more protected than a non-main branch it is kept in sync with.
	AutoRebase *bool `json:"auto_rebase,omitempty" xml:"auto_rebase,omitempty"`
	// ID of the branch to keep this branch in sync with: while `auto_rebase` is on, its new versions are pulled in automatically and commit counts compare against it. Pass the main branch's ID to sync with main again. Must be the main branch or the active branch this branch was created from (`parent_branch_id`). At most 10 branches can be kept in sync with one another in a row. Cannot be set on the main branch.
	SyncBranchId *string `json:"sync_branch_id,omitempty" xml:"sync_branch_id,omitempty"`
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetBranchId() (value string) {
	if b == nil {
		return
	}
	return b.BranchId
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetAgentId() (value string) {
	if b == nil {
		return
	}
	return b.AgentId
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetName() (value *string) {
	if b == nil {
		return
	}
	return b.Name
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetDescription() (value *string) {
	if b == nil {
		return
	}
	return b.Description
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetIsArchived() (value *bool) {
	if b == nil {
		return
	}
	return b.IsArchived
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetProtectionStatus() (value *types.BranchProtectionStatus) {
	if b == nil {
		return
	}
	return b.ProtectionStatus
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetAutoRebase() (value *bool) {
	if b == nil {
		return
	}
	return b.AutoRebase
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetSyncBranchId() (value *string) {
	if b == nil {
		return
	}
	return b.SyncBranchId
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetBranchId(branchId string) {
	b.BranchId = branchId
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetAgentId(agentId string) {
	b.AgentId = agentId
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetName(name *string) {
	b.Name = name
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetDescription(description *string) {
	b.Description = description
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetIsArchived(isArchived *bool) {
	b.IsArchived = isArchived
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetProtectionStatus(protectionStatus *types.BranchProtectionStatus) {
	b.ProtectionStatus = protectionStatus
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetAutoRebase(autoRebase *bool) {
	b.AutoRebase = autoRebase
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) SetSyncBranchId(syncBranchId *string) {
	b.SyncBranchId = syncBranchId
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch to string"
	}
	return string(jsonData)
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, b)
}

func (b *BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch) MarshalJSON() ([]byte, error) {
	type embed BodyUpdateAgentBranchV1ConvaiAgentsAgentIdBranchesBranchIdPatch
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}

type BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost struct {
	// The ID of the target branch to merge into.
	TargetBranchId string `json:"-" url:"target_branch_id" explode:"true" serializationStyle:"form" queryParam:"target_branch_id" required:"true"`
	// Unique identifier for the source branch to merge from.
	SourceBranchId string `json:"-" url:"-"`
	// The id of an agent. This is returned on agent creation.
	AgentId string `json:"-" url:"-"`
	// Whether to archive the source branch after merging
	ArchiveSourceBranch *bool `json:"archive_source_branch,omitempty" xml:"archive_source_branch,omitempty"`
	// Keep the source branch's value for every conflict instead of sending `conflict_resolutions`
	Force *bool `json:"force,omitempty" xml:"force,omitempty"`
	// Side to keep, or custom text where the conflict accepts it, for each conflict the preview reported. A merge or rebase with conflicts is rejected unless there is one for every conflict, sent with both tip ids. On a merge it can't be combined with `force`, which lets the source win every conflict instead.
	ConflictResolutions []*types.ConflictResolution `json:"conflict_resolutions,omitempty" xml:"conflict_resolutions,omitempty"`
	// Source branch tip version the conflicts were resolved against (`source_tip_version_id` of the preview). The request fails with 409 if the branch moved since.
	SourceTipId *string `json:"source_tip_id,omitempty" xml:"source_tip_id,omitempty"`
	// Target branch tip version the conflicts were resolved against (`target_tip_version_id` of the preview). The request fails with 409 if the branch moved since.
	TargetTipId *string `json:"target_tip_id,omitempty" xml:"target_tip_id,omitempty"`
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetTargetBranchId() (value string) {
	if b == nil {
		return
	}
	return b.TargetBranchId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetSourceBranchId() (value string) {
	if b == nil {
		return
	}
	return b.SourceBranchId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetAgentId() (value string) {
	if b == nil {
		return
	}
	return b.AgentId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetArchiveSourceBranch() (value *bool) {
	if b == nil {
		return
	}
	return b.ArchiveSourceBranch
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetForce() (value *bool) {
	if b == nil {
		return
	}
	return b.Force
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetConflictResolutions() (value []*types.ConflictResolution) {
	if b == nil {
		return
	}
	return b.ConflictResolutions
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetSourceTipId() (value *string) {
	if b == nil {
		return
	}
	return b.SourceTipId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetTargetTipId() (value *string) {
	if b == nil {
		return
	}
	return b.TargetTipId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetTargetBranchId(targetBranchId string) {
	b.TargetBranchId = targetBranchId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetSourceBranchId(sourceBranchId string) {
	b.SourceBranchId = sourceBranchId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetAgentId(agentId string) {
	b.AgentId = agentId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetArchiveSourceBranch(archiveSourceBranch *bool) {
	b.ArchiveSourceBranch = archiveSourceBranch
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetForce(force *bool) {
	b.Force = force
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetConflictResolutions(conflictResolutions []*types.ConflictResolution) {
	b.ConflictResolutions = conflictResolutions
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetSourceTipId(sourceTipId *string) {
	b.SourceTipId = sourceTipId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) SetTargetTipId(targetTipId *string) {
	b.TargetTipId = targetTipId
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost to string"
	}
	return string(jsonData)
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, b)
}

func (b *BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost) MarshalJSON() ([]byte, error) {
	type embed BodyMergeABranchIntoATargetBranchV1ConvaiAgentsAgentIdBranchesSourceBranchIdMergePost
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}

type BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost struct {
	// The ID of the branch to pull changes from. Defaults to the agent's main branch.
	SourceBranchId *string `json:"-" url:"source_branch_id,omitempty" explode:"true" serializationStyle:"form" queryParam:"source_branch_id"`
	// Unique identifier for the source branch to merge from.
	BranchId string `json:"-" url:"-"`
	// The id of an agent. This is returned on agent creation.
	AgentId string `json:"-" url:"-"`
	// Side to keep, or custom text where the conflict accepts it, for each conflict the preview reported. A merge or rebase with conflicts is rejected unless there is one for every conflict, sent with both tip ids. On a merge it can't be combined with `force`, which lets the source win every conflict instead.
	ConflictResolutions []*types.ConflictResolution `json:"conflict_resolutions,omitempty" xml:"conflict_resolutions,omitempty"`
	// Tip version of the branch being rebased (`source_tip_version_id` of the rebase preview) the conflicts were resolved against. The request fails with 409 if it moved since.
	BranchTipId *string `json:"branch_tip_id,omitempty" xml:"branch_tip_id,omitempty"`
	// Tip version of the branch the changes are pulled from (`source_branch_id`, the main branch by default; `target_tip_version_id` of the rebase preview) the conflicts were resolved against. The request fails with 409 if it moved since.
	SourceTipId *string `json:"source_tip_id,omitempty" xml:"source_tip_id,omitempty"`
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) GetSourceBranchId() (value *string) {
	if b == nil {
		return
	}
	return b.SourceBranchId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) GetBranchId() (value string) {
	if b == nil {
		return
	}
	return b.BranchId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) GetAgentId() (value string) {
	if b == nil {
		return
	}
	return b.AgentId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) GetConflictResolutions() (value []*types.ConflictResolution) {
	if b == nil {
		return
	}
	return b.ConflictResolutions
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) GetBranchTipId() (value *string) {
	if b == nil {
		return
	}
	return b.BranchTipId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) GetSourceTipId() (value *string) {
	if b == nil {
		return
	}
	return b.SourceTipId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) SetSourceBranchId(sourceBranchId *string) {
	b.SourceBranchId = sourceBranchId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) SetBranchId(branchId string) {
	b.BranchId = branchId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) SetAgentId(agentId string) {
	b.AgentId = agentId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) SetConflictResolutions(conflictResolutions []*types.ConflictResolution) {
	b.ConflictResolutions = conflictResolutions
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) SetBranchTipId(branchTipId *string) {
	b.BranchTipId = branchTipId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) SetSourceTipId(sourceTipId *string) {
	b.SourceTipId = sourceTipId
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost to string"
	}
	return string(jsonData)
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, b)
}

func (b *BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost) MarshalJSON() ([]byte, error) {
	type embed BodyRebaseABranchOntoMainV1ConvaiAgentsAgentIdBranchesBranchIdRebasePost
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}

type BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost struct {
	// Unique identifier for the branch.
	BranchId string `json:"-" url:"-"`
	// The id of an agent. This is returned on agent creation.
	AgentId string `json:"-" url:"-"`
	// Version of the agent whose content the branch goes back to.
	VersionId string `json:"version_id" xml:"version_id" required:"true"`
	// Tip version of the branch the caller last saw. If the branch has a different tip when the revert runs, nothing changes and the request fails with 409 `branch_tip_changed`: load the branch again and retry.
	ExpectedTipVersionId string `json:"expected_tip_version_id" xml:"expected_tip_version_id" required:"true"`
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) GetBranchId() (value string) {
	if b == nil {
		return
	}
	return b.BranchId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) GetAgentId() (value string) {
	if b == nil {
		return
	}
	return b.AgentId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) GetVersionId() (value string) {
	if b == nil {
		return
	}
	return b.VersionId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) GetExpectedTipVersionId() (value string) {
	if b == nil {
		return
	}
	return b.ExpectedTipVersionId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) SetBranchId(branchId string) {
	b.BranchId = branchId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) SetAgentId(agentId string) {
	b.AgentId = agentId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) SetVersionId(versionId string) {
	b.VersionId = versionId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) SetExpectedTipVersionId(expectedTipVersionId string) {
	b.ExpectedTipVersionId = expectedTipVersionId
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost to string"
	}
	return string(jsonData)
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, b); err != nil {
		return err
	}
	type alias BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*b = BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost(tmp)
	return nil
}

func (b *BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost) MarshalJSON() ([]byte, error) {
	type embed BodyRevertABranchToAVersionV1ConvaiAgentsAgentIdBranchesBranchIdRevertPost
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}

var (
	listBranchesRequestFieldIncludeArchived     = big.NewInt(1 << 0)
	listBranchesRequestFieldLimit               = big.NewInt(1 << 1)
	listBranchesRequestFieldPage                = big.NewInt(1 << 2)
	listBranchesRequestFieldIncludeCommitStatus = big.NewInt(1 << 3)
)

type ListBranchesRequest struct {
	IncludeArchived     *bool `json:"-" url:"include_archived,omitempty"`
	Limit               *int  `json:"-" url:"limit,omitempty"`
	Page                *int  `json:"-" url:"page,omitempty"`
	IncludeCommitStatus *bool `json:"-" url:"include_commit_status,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListBranchesRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetIncludeArchived sets the IncludeArchived field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBranchesRequest) SetIncludeArchived(includeArchived *bool) {
	l.IncludeArchived = includeArchived
	l.require(listBranchesRequestFieldIncludeArchived)
}

// SetLimit sets the Limit field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBranchesRequest) SetLimit(limit *int) {
	l.Limit = limit
	l.require(listBranchesRequestFieldLimit)
}

// SetPage sets the Page field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBranchesRequest) SetPage(page *int) {
	l.Page = page
	l.require(listBranchesRequestFieldPage)
}

// SetIncludeCommitStatus sets the IncludeCommitStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBranchesRequest) SetIncludeCommitStatus(includeCommitStatus *bool) {
	l.IncludeCommitStatus = includeCommitStatus
	l.require(listBranchesRequestFieldIncludeCommitStatus)
}

var (
	previewMergeBranchesRequestFieldTargetBranchId                            = big.NewInt(1 << 0)
	previewMergeBranchesRequestFieldForce                                     = big.NewInt(1 << 1)
	previewMergeBranchesRequestFieldIncludeProcedureGeneratedWorkflowElements = big.NewInt(1 << 2)
)

type PreviewMergeBranchesRequest struct {
	TargetBranchId                            string `json:"-" url:"target_branch_id,omitempty"`
	Force                                     *bool  `json:"-" url:"force,omitempty"`
	IncludeProcedureGeneratedWorkflowElements *bool  `json:"-" url:"include_procedure_generated_workflow_elements,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (p *PreviewMergeBranchesRequest) require(field *big.Int) {
	if p.explicitFields == nil {
		p.explicitFields = big.NewInt(0)
	}
	p.explicitFields.Or(p.explicitFields, field)
}

// SetTargetBranchId sets the TargetBranchId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PreviewMergeBranchesRequest) SetTargetBranchId(targetBranchId string) {
	p.TargetBranchId = targetBranchId
	p.require(previewMergeBranchesRequestFieldTargetBranchId)
}

// SetForce sets the Force field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PreviewMergeBranchesRequest) SetForce(force *bool) {
	p.Force = force
	p.require(previewMergeBranchesRequestFieldForce)
}

// SetIncludeProcedureGeneratedWorkflowElements sets the IncludeProcedureGeneratedWorkflowElements field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PreviewMergeBranchesRequest) SetIncludeProcedureGeneratedWorkflowElements(includeProcedureGeneratedWorkflowElements *bool) {
	p.IncludeProcedureGeneratedWorkflowElements = includeProcedureGeneratedWorkflowElements
	p.require(previewMergeBranchesRequestFieldIncludeProcedureGeneratedWorkflowElements)
}

var (
	previewRebaseBranchesRequestFieldSourceBranchId                            = big.NewInt(1 << 0)
	previewRebaseBranchesRequestFieldIncludeProcedureGeneratedWorkflowElements = big.NewInt(1 << 1)
)

type PreviewRebaseBranchesRequest struct {
	SourceBranchId                            *string `json:"-" url:"source_branch_id,omitempty"`
	IncludeProcedureGeneratedWorkflowElements *bool   `json:"-" url:"include_procedure_generated_workflow_elements,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (p *PreviewRebaseBranchesRequest) require(field *big.Int) {
	if p.explicitFields == nil {
		p.explicitFields = big.NewInt(0)
	}
	p.explicitFields.Or(p.explicitFields, field)
}

// SetSourceBranchId sets the SourceBranchId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PreviewRebaseBranchesRequest) SetSourceBranchId(sourceBranchId *string) {
	p.SourceBranchId = sourceBranchId
	p.require(previewRebaseBranchesRequestFieldSourceBranchId)
}

// SetIncludeProcedureGeneratedWorkflowElements sets the IncludeProcedureGeneratedWorkflowElements field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (p *PreviewRebaseBranchesRequest) SetIncludeProcedureGeneratedWorkflowElements(includeProcedureGeneratedWorkflowElements *bool) {
	p.IncludeProcedureGeneratedWorkflowElements = includeProcedureGeneratedWorkflowElements
	p.require(previewRebaseBranchesRequestFieldIncludeProcedureGeneratedWorkflowElements)
}
