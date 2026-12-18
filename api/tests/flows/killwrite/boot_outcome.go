package killwrite

type bootOutcome struct {
	commits int
	totals  Totals
	end     bootEnd
	err     error
}
