package late

type Unbound struct{}

func (Unbound) Error() string {
	return "late: value is not bound"
}
