package response

type HealthBody struct {
	Success bool       `json:"success"`
	Data    HealthData `json:"data"`
}
