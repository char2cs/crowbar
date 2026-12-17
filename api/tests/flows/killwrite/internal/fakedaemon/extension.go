package fakedaemon

type fakeExtension struct {
	ID      string `json:"id"`
	Desired string `json:"desired"`
	Version string `json:"version"`
}
