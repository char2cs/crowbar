package migration

type LegacyClass string

const (
	ClassProject            LegacyClass = "project"
	ClassDeletingProject    LegacyClass = "deleting_project"
	ClassHomeWorkspace      LegacyClass = "home_workspace"
	ClassRepo               LegacyClass = "repo"
	ClassRepoInUserFolder   LegacyClass = "repo_in_user_folder"
	ClassRepoOutsidePath    LegacyClass = "repo_outside_project_path"
	ClassDeletingRepo       LegacyClass = "deleting_repo"
	ClassDefaultCheckout    LegacyClass = "default_checkout"
	ClassProvisioned        LegacyClass = "provisioned_workspace"
	ClassHeldPlaceholder    LegacyClass = "held_placeholder"
	ClassUnheldPlaceholder  LegacyClass = "unheld_placeholder"
	ClassDeletedWorkspace   LegacyClass = "deleted_workspace"
	ClassWorkspaceUnderChat LegacyClass = "workspace_under_chat"
	ClassUserFolder         LegacyClass = "user_folder"
	ClassChat               LegacyClass = "chat"
	ClassUnknown            LegacyClass = "unknown"
	ClassOrphan             LegacyClass = "orphan"
)
