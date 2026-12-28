package extensionview

type Facts struct {
	Title string `json:"title"`
	Rows  []Fact `json:"rows"`
}

type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Tone  string `json:"tone"`
	Note  string `json:"note,omitempty"`
}
