package pull

type State struct {
	Protected bool    `json:"protected"`
	Answered  bool    `json:"answered"`
	PR        *PRInfo `json:"pr,omitempty"`
}
