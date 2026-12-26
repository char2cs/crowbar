package session

type ReconnectSpec struct {
	Max       int `yaml:"max"`
	BackoffMS int `yaml:"backoff_ms"`
}
