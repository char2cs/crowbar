package activityview

type Facts struct {
	Title string `json:"title"`
	Rows  []Fact `json:"rows"`
}
