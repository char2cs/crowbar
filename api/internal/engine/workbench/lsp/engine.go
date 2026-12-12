package lsp

type Engine interface {
	Assistant
	Navigator
	Actions
	Outline
	Commander
	Opener
	Observer
	Snapshotter
	Lifecycle
}
