package guest

type Field struct {
	ID          string
	Label       string
	Kind        FieldKind
	Required    bool
	Default     *string
	Placeholder *string
	Pattern     *string
	ShowIf      *ShowIf
}
