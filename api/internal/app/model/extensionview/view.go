package extensionview

import "github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"

type View struct {
	ID            string       `json:"id"`
	Name          string       `json:"name,omitempty"`
	Desired       string       `json:"desired"`
	State         string       `json:"state"`
	Reason        string       `json:"reason,omitempty"`
	Version       string       `json:"version"`
	Digest        string       `json:"digest"`
	InstallID     string       `json:"installId"`
	StagedVersion string       `json:"stagedVersion,omitempty"`
	Author        string       `json:"author"`
	Description   string       `json:"description,omitempty"`
	Adds          []Add        `json:"adds"`
	Tools         []Tool       `json:"tools"`
	Status        []StatusLine `json:"status,omitempty"`
	Facts         *Facts       `json:"facts,omitempty"`
	HermesLeftOut bool         `json:"hermesLeftOut,omitempty"`
	Outcome       string       `json:"outcome,omitempty"`
	Staged        *StagedView  `json:"staged,omitempty"`
	Stopped       []StoppedJob `json:"stopped,omitempty"`
	NeedsKeychain bool         `json:"needsKeychain,omitempty"`

	*contributioncatalog.SettingsDeclaration
}
