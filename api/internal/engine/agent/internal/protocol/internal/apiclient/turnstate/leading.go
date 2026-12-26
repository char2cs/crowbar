package turnstate

type Leading interface {
	ArmLead(lead string)
	Lead() string
	SpendLead(lead string)
}
