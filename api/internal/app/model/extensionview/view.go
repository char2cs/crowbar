package extensionview

import (
	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview/activityview"
)

type View struct {
	ID            string                    `json:"id"`
	Name          string                    `json:"name,omitempty"`
	Desired       string                    `json:"desired"`
	State         string                    `json:"state"`
	Reason        string                    `json:"reason,omitempty"`
	Version       string                    `json:"version"`
	Digest        string                    `json:"digest"`
	InstallID     string                    `json:"installId"`
	StagedVersion string                    `json:"stagedVersion,omitempty"`
	Review        string                    `json:"review,omitempty"`
	Author        string                    `json:"author"`
	Description   string                    `json:"description,omitempty"`
	Bundled       bool                      `json:"bundled,omitempty"`
	Adds          []Add                     `json:"adds"`
	Tools         []Tool                    `json:"tools"`
	Status        []activityview.StatusLine `json:"status,omitempty"`
	Facts         *activityview.Facts       `json:"facts,omitempty"`
	LeftOutBy     []activityview.AgentLimit `json:"leftOutBy,omitempty"`
	Outcome       string                    `json:"outcome,omitempty"`
	Staged        *StagedView               `json:"staged,omitempty"`
	Stopped       []activityview.StoppedJob `json:"stopped,omitempty"`
	NeedsKeychain bool                      `json:"needsKeychain,omitempty"`

	*contributioncatalog.SettingsDeclaration
}
