package manifest

const (
	whenSpace  = "space"
	whenThread = "thread"
	whenFolder = "folder"
)

func validateCommands(parsed Manifest) error {
	key := member(keyContrib, "commands")
	for index, command := range parsed.Contributes.Commands {
		if err := validateCommand(parsed, element(key, index), command); err != nil {
			return err
		}
	}
	return nil
}

func validateCommand(
	parsed Manifest,
	key string,
	command Command,
) error {
	if !isToken(command.ID) {
		return reject(member(key, "id"), reasonToken)
	}
	if err := requireFields(required{key: member(key, "title"), value: command.Title}); err != nil {
		return err
	}
	if err := requireOneOf(member(key, "when"), command.When, whenSpace, whenThread, whenFolder); err != nil {
		return err
	}
	if command.Opens == nil {
		return nil
	}
	if command.Opens.Modal != "" {
		return reject(member(member(key, "opens"), "modal"), reasonNoModalOpens)
	}
	return validateOpens(parsed, member(key, "opens"), command.Opens)
}
