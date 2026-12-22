package prompt

type Handoff interface {
	Wrapper() string
	ResumeWrapper() string
	Lineage() string
}
