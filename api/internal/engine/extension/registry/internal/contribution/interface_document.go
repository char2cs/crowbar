package contribution

type interfaceDocument struct {
	Functions []Function `json:"functions"`
	Events    []Event    `json:"events"`
}
