package obligation

type dueFact struct {
	Thread  string `json:"thread"`
	Move    string `json:"move"`
	Prepare string `json:"prepare"`
}
