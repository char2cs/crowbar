package hermesfake

type eventParams struct {
	Type        string `json:"type"`
	SessionID   string `json:"session_id"`
	Generation  string `json:"execution_generation"`
	AdmissionID string `json:"admission_id"`
	Payload     any    `json:"payload"`
}
