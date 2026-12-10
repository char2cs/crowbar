package model

type ExtensionView struct {
	ID            string `json:"id"`
	Desired       string `json:"desired"`
	State         string `json:"state"`
	Reason        string `json:"reason,omitempty"`
	Version       string `json:"version"`
	Digest        string `json:"digest"`
	StagedVersion string `json:"stagedVersion,omitempty"`
}
