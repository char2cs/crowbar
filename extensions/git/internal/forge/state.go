package forge

type State struct {
	Protected bool    `json:"protected"`
	PR        *PRInfo `json:"pr,omitempty"`
}
