package domain

type WorkspaceProvisioning string

const (
	WorkspaceProvisioned WorkspaceProvisioning = "provisioned"
	WorkspacePlaceholder WorkspaceProvisioning = "placeholder"
	WorkspaceShared      WorkspaceProvisioning = "shared"
)
