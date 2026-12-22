package extensionview

type View struct {
	ID            string `json:"id"`
	Desired       string `json:"desired"`
	State         string `json:"state"`
	Reason        string `json:"reason,omitempty"`
	Version       string `json:"version"`
	Digest        string `json:"digest"`
	InstallID     string `json:"installId"`
	StagedVersion string `json:"stagedVersion,omitempty"`
	Author        string `json:"author"`
	Adds          []Add  `json:"adds"`
	Tools         []Tool `json:"tools"`
}
