package model

type TreeView struct {
	Space   string           `json:"spaceId"`
	Folders []FolderView     `json:"folders"`
	Threads []TreeThreadView `json:"threads"`
}
