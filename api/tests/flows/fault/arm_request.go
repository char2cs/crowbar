package fault

type armRequest struct {
	Op     string `json:"op"`
	Status int    `json:"status"`
	Times  int    `json:"times"`
}
