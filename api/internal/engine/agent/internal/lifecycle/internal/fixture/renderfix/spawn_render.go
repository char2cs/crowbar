package renderfix

type FakeHookURL struct{}

func (FakeHookURL) Read(
	home string,
) (
	string,
	error,
) {
	return "http://" + home, nil
}

type FakePromptTexts struct{}

func (FakePromptTexts) HandoffPointer() string {
	return "pointer"
}

func (FakePromptTexts) CapabilitiesInstruction() string {
	return "capabilities"
}

type FakeTokens struct{}

func (FakeTokens) MintRunner(
	runnerID string,
) string {
	return "run-" + runnerID
}

func (FakeTokens) MintRelay(
	relayID string,
) string {
	return "relay-" + relayID
}
