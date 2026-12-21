package slash

const (
	CatalogItemKindSkill   = "skill"
	CatalogItemKindBuiltin = "builtin"
	CatalogItemKindCommand = "command"
)

type CatalogItem struct {
	ID          string
	Kind        string
	Label       string
	Description string
	InsertText  string
	Source      string
	Terminal    bool
}
