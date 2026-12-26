package provider

type PromptTyping struct {
	Input             string
	Submit            string
	Interrupt         string
	AcceptsDuring     []string
	ComposerRowPrefix string
	ComposerGhost     string
	SkipPrefixes      []string
	SkipSuffixes      []string
}
