package kind

type Capability struct {
	Kind    Kind `json:"kind"`
	Enabled bool `json:"enabled"`
}
