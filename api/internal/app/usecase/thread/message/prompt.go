package message

func New(
	prompter Prompter,
) Prompts {
	return &promptService{prompter: prompter}
}
