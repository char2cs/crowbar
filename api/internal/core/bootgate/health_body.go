package bootgate

type healthBody struct {
	Success bool       `json:"success"`
	Data    healthData `json:"data"`
}
