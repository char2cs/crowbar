package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	submitAction         = "git.new-thread"
	remoteBranchesAction = "git.remote-branches"
	fieldWhere           = "where"
	fieldName            = "name"
	fieldRemote          = "remote"
	fieldLock            = "lock"
	labelWhere           = "Branch"
	labelName            = "Branch name"
	labelRemote          = "Import branch"
	labelLock            = "Lock at import"
	labelWorktree        = "this worktree"
	labelNewBranch       = "New branch"
	labelImport          = "Import branch"
	placeholderName      = "Automatic name"
	placeholderRemote    = "Fetching branches from the remote…"
	branchSeparator      = " · "
	modeParam            = "mode"
	modeImport           = "import"
)

func footerFor(
	branch string,
	mode string,
) guest.Footer {
	return guest.Footer{
		Submit: submitAction,
		Fields: []guest.Field{
			whereField(branch, mode),
			nameField(),
			remoteField(),
			lockField(),
		},
	}
}

func whereField(
	branch string,
	mode string,
) guest.Field {
	chosen := WhereWorktree
	if mode == modeImport {
		chosen = WhereImport
	}
	return guest.Field{
		ID:       fieldWhere,
		Label:    labelWhere,
		Required: true,
		Default:  pointer(string(chosen)),
		Kind: guest.FieldKind{
			Type: guest.FieldSelect,
			Options: guest.OptionsSource{Fixed: []guest.Choice{
				{Value: string(WhereWorktree), Label: worktreeLabel(branch), Enabled: true},
				{Value: string(WhereNewBranch), Label: labelNewBranch, Enabled: true},
				{Value: string(WhereImport), Label: labelImport, Enabled: true},
			}},
		},
	}
}

func nameField() guest.Field {
	return guest.Field{
		ID:          fieldName,
		Label:       labelName,
		Kind:        guest.FieldKind{Type: guest.FieldText},
		Placeholder: pointer(placeholderName),
		ShowIf:      &guest.ShowIf{Field: fieldWhere, Value: string(WhereNewBranch)},
	}
}

func remoteField() guest.Field {
	return guest.Field{
		ID:          fieldRemote,
		Label:       labelRemote,
		Required:    true,
		Placeholder: pointer(placeholderRemote),
		Kind: guest.FieldKind{
			Type:    guest.FieldSelect,
			Options: guest.OptionsSource{FromAction: remoteBranchesAction},
		},
		ShowIf: &guest.ShowIf{Field: fieldWhere, Value: string(WhereImport)},
	}
}

func lockField() guest.Field {
	return guest.Field{
		ID:     fieldLock,
		Label:  labelLock,
		Kind:   guest.FieldKind{Type: guest.FieldToggle},
		ShowIf: &guest.ShowIf{Field: fieldWhere, Value: string(WhereImport)},
	}
}

func worktreeLabel(branch string) string {
	if branch == "" {
		return labelWorktree
	}
	return branch + branchSeparator + labelWorktree
}

func pointer(value string) *string {
	return &value
}
