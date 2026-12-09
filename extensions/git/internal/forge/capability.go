package forge

type Capability struct {
	Kind    Kind `json:"kind"`
	Enabled bool `json:"enabled"`
}
