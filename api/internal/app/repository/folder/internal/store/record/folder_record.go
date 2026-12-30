package record

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const FoldersTable = "folders"

type FolderRecord struct {
	ID             string `json:"id"             gorm:"column:id;primaryKey"`
	Space          string `json:"space"          gorm:"column:space;index"`
	Parent         string `json:"parent"         gorm:"column:parent"`
	Order          int    `json:"order"          gorm:"column:ord"`
	Owner          string `json:"owner"          gorm:"column:owner"`
	OwnerKey       string `json:"ownerKey"       gorm:"column:owner_key"`
	Path           string `json:"path"           gorm:"column:path"`
	Icon           string `json:"icon"           gorm:"column:icon"`
	TitleFrom      string `json:"titleFrom"      gorm:"column:title_from"`
	Font           string `json:"font"           gorm:"column:font"`
	Label          string `json:"label"          gorm:"column:label"`
	Subtext        string `json:"subtext"        gorm:"column:subtext"`
	View           string `json:"view"           gorm:"column:view"`
	StateKind      string `json:"stateKind"      gorm:"column:state_kind"`
	StateOperation string `json:"stateOperation" gorm:"column:state_operation"`
	StateReason    string `json:"stateReason"    gorm:"column:state_reason"`
	Detached       bool   `json:"detached"       gorm:"column:detached"`
	Rev            uint64 `json:"rev"            gorm:"column:rev"`
	ForThread      string `json:"forThread"      gorm:"column:for_thread"`
	NewestFirst    bool   `json:"newestFirst,omitempty"    gorm:"column:newest_first"`
	Folded         bool   `json:"folded,omitempty"         gorm:"column:folded"`
	Fixed          bool   `json:"fixed,omitempty"          gorm:"column:fixed"`
	Attention      string `json:"attention,omitempty"      gorm:"column:attention"`
	FlowExtension  string `json:"flowExtension,omitempty"  gorm:"column:flow_extension"`
	FlowID         string `json:"flowId,omitempty"         gorm:"column:flow_id"`
	Removing       bool   `json:"removing,omitempty"       gorm:"column:removing"`
}

func (FolderRecord) TableName() string {
	return FoldersTable
}

func FolderRecordOf(
	stored folder.Folder,
) FolderRecord {
	return FolderRecord{
		ID:             stored.ID,
		Space:          stored.Space,
		Parent:         stored.Parent,
		Order:          stored.Order,
		Owner:          stored.Owner().String(),
		OwnerKey:       stored.OwnerKey,
		Path:           stored.Path,
		Icon:           stored.Style.Icon,
		TitleFrom:      string(stored.Style.TitleFrom),
		Font:           string(stored.Style.Font),
		Label:          stored.Style.Label,
		Subtext:        stored.Style.Subtext,
		View:           stored.Style.View,
		StateKind:      string(stored.State.Kind),
		StateOperation: stored.State.Operation,
		StateReason:    stored.State.Reason,
		Detached:       stored.Detached,
		Rev:            stored.Rev,
		ForThread:      stored.ForThread().String(),
		NewestFirst:    stored.Options.NewestFirst,
		Folded:         stored.Options.Folded,
		Fixed:          stored.Options.Fixed,
		Attention:      string(stored.Options.Attention),
		FlowExtension:  stored.Options.Flow.Extension.String(),
		FlowID:         string(stored.Options.Flow.ID),
		Removing:       stored.Removing,
	}
}

func (r FolderRecord) Folder() (
	stored folder.Folder,
	err error,
) {
	owner, err := folder.ParseOwner(r.Owner)
	if err != nil {
		return folder.Folder{}, fmt.Errorf("folder record %s: %w", r.ID, err)
	}
	fields := folder.Folder{
		ID:       r.ID,
		Space:    r.Space,
		Parent:   r.Parent,
		Order:    r.Order,
		OwnerKey: r.OwnerKey,
		Path:     r.Path,
		Style: style.Style{
			Icon:      r.Icon,
			TitleFrom: style.TitleFrom(r.TitleFrom),
			Font:      style.Font(r.Font),
			Label:     r.Label,
			Subtext:   r.Subtext,
			View:      r.View,
		},
		State: folder.State{
			Kind:      folder.StateKind(r.StateKind),
			Operation: r.StateOperation,
			Reason:    r.StateReason,
		},
		Detached: r.Detached,
		Rev:      r.Rev,
		Options:  r.options(),
		Removing: r.Removing,
	}
	return folder.Restore(fields, owner, thread.ID(r.ForThread)), nil
}

func (r FolderRecord) options() option.Options {
	return option.Options{
		NewestFirst: r.NewestFirst,
		Folded:      r.Folded,
		Fixed:       r.Fixed,
		Attention:   option.Attention(r.Attention),
		Flow:        threadflow.Ref{Extension: extension.ID(r.FlowExtension), ID: threadflow.ID(r.FlowID)},
	}
}
