package spec

const CapturedNamespace = "captured"

type FrameCapture struct {
	In      WireRef           `yaml:"in"`
	When    WhenMap           `yaml:"when"`
	Capture map[string]string `yaml:"capture"`
}
