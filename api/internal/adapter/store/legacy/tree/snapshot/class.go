package snapshot

type Class string

const (
	ClassProject            Class = "project"
	ClassDeletingProject    Class = "deleting_project"
	ClassHomeWorkspace      Class = "home_workspace"
	ClassRepo               Class = "repo"
	ClassRepoInUserFolder   Class = "repo_in_user_folder"
	ClassRepoOutsidePath    Class = "repo_outside_project_path"
	ClassDeletingRepo       Class = "deleting_repo"
	ClassDefaultCheckout    Class = "default_checkout"
	ClassProvisioned        Class = "provisioned_workspace"
	ClassHeldPlaceholder    Class = "held_placeholder"
	ClassUnheldPlaceholder  Class = "unheld_placeholder"
	ClassDeletedWorkspace   Class = "deleted_workspace"
	ClassWorkspaceUnderChat Class = "workspace_under_chat"
	ClassUserFolder         Class = "user_folder"
	ClassChat               Class = "chat"
	ClassUnknown            Class = "unknown"
	ClassOrphan             Class = "orphan"
)
