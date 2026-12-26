package runtimespec

type HooksWire struct {
	Format               string   `yaml:"format"`
	Delivery             string   `yaml:"delivery"`
	RequirePayloadFields []string `yaml:"require_payload_fields"`
}
