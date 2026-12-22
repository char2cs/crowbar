package prompt

type Texts interface {
	HandoffPointer() string
	CapabilitiesInstruction() string
}
