package respond

type HealthBody struct {
	Success bool       `json:"success"`
	Data    HealthData `json:"data"`
}
