package model

type ExtensionView struct {
	ID            string          `json:"id"`
	Desired       string          `json:"desired"`
	State         string          `json:"state"`
	Reason        string          `json:"reason,omitempty"`
	Version       string          `json:"version"`
	Digest        string          `json:"digest"`
	InstallID     string          `json:"installId"`
	StagedVersion string          `json:"stagedVersion,omitempty"`
	Author        string          `json:"author"`
	Adds          []ExtensionAdd  `json:"adds"`
	Tools         []ExtensionTool `json:"tools"`
}
