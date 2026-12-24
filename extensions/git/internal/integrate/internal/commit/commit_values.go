package commit

type commitValues struct {
	Message string   `json:"message"`
	Paths   []string `json:"paths"`
	Skipped []string `json:"skipped"`
}
