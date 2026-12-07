package contribution

const (
	whenSpace  = "space"
	whenThread = "thread"
	whenFolder = "folder"
)

func checkCommands(set Set) error {
	key := member(keyContrib, "commands")
	for index, command := range set.Commands {
		if err := checkCommand(set, element(key, index), command); err != nil {
			return err
		}
	}
	return nil
}

func checkCommand(
	set Set,
	key string,
	command Command,
) error {
	if err := requireToken(member(key, "id"), command.ID); err != nil {
		return err
	}
	if err := requireFields(field{key: member(key, "title"), value: command.Title}); err != nil {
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
	return checkOpens(set, member(key, "opens"), command.Opens)
}
