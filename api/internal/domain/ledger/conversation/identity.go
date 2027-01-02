package conversation

type identity struct {
	RequestID      string `json:"requestId"`
	MessageID      string `json:"messageId"`
	Reply          string `json:"reply"`
	ToolID         string `json:"toolId"`
	SpawnToolID    string `json:"spawnToolId"`
	AddressesScope string `json:"addressesScope"`
	AskID          string `json:"askId"`
	ShellID        string `json:"shellId"`
	Phase          string `json:"phase"`
	Op             string `json:"op"`
}
