package grant

type Ask struct {
	Capabilities []Capability
	Templates    map[string]Template
	Tools        []Tool
}
