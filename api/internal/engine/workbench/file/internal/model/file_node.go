package model

type FileNode struct {
	Name     string       `json:"name"`
	Path     string       `json:"path"`
	Type     FileNodeType `json:"type"`
	Children []FileNode   `json:"children,omitempty"`
}
