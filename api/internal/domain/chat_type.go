package domain

type ChatType string

const (
	ChatTypeChat     ChatType = "chat"
	ChatTypeFolder   ChatType = "folder"
	ChatTypeWorkflow ChatType = "workflow"
)
