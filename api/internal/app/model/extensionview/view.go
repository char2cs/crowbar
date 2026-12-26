package extensionview

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
)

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
	Adds          []Add        `json:"adds"`
	Tools         []Tool       `json:"tools"`
	Status        []StatusLine `json:"status,omitempty"`
	HermesLeftOut bool         `json:"hermesLeftOut,omitempty"`
	Outcome       string       `json:"outcome,omitempty"`
	Staged        *StagedView  `json:"staged,omitempty"`
	RetryAt       time.Time    `json:"retryAt,omitzero"`
	NeedsKeychain bool         `json:"needsKeychain,omitempty"`

	*contributioncatalog.SettingsDeclaration
}
