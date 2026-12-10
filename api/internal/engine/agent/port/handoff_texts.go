package port

type HandoffTexts interface {
	Wrapper() string
	ResumeWrapper() string
	Lineage() string
}
