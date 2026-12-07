package model

const (
	CatalogItemKindSkill   = "skill"
	CatalogItemKindBuiltin = "builtin"
	CatalogItemKindCommand = "command"
)

type SlashCatalogItem struct {
	ID          string
	Kind        string
	Label       string
	Description string
	InsertText  string
	Source      string
	Terminal    bool
}
