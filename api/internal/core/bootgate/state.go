package bootgate

type State string

const (
	StateMigrating State = "migrating"
	StateHalted    State = "halted"
)

func (s State) words() [2]string {
	switch s {
	case StateMigrating:
		return [2]string{"Crowbar is updating your data… this page reloads by itself.", ""}
	case StateHalted:
		return [2]string{
			"Crowbar could not start.",
			"Fix the cause above and restart Crowbar. This page will reload once it is running.",
		}
	}
	return [2]string{}
}
