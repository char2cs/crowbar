package activityview

type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Tone  string `json:"tone"`
	Note  string `json:"note,omitempty"`
}
