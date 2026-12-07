package terminal

type exitMessage struct {
	Type string `json:"type"`
	Code int    `json:"code"`
}
