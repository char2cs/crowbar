package newthread

type Flow struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Badge    *Badge `json:"badge,omitempty"`
	Submit   bool   `json:"submit"`
}
