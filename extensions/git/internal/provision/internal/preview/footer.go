package preview

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/choice"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/form"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
)

const (
	SubmitAction         = "git.new-thread"
	remoteBranchesAction = "git.remote-branches"
	fieldWhere           = "where"
	fieldName            = "name"
	fieldRemote          = "remote"
	fieldLock            = "lock"
	labelWhere           = "Branch"
	labelName            = "Branch name"
	labelRemote          = "Remote branch"
	labelLock            = "Lock at import"
	labelWorktree        = "this worktree"
	labelNewBranch       = "New branch"
	labelImport          = "Import branch"
	placeholderName      = "Automatic name"
	placeholderRemote    = "Fetching branches from the remote…"
	branchSeparator      = " · "
	ModeParam            = "mode"
	modeImport           = "import"
)

func FooterFor(
	branch string,
	mode string,
) form.Footer {
	return form.Footer{
		Submit: SubmitAction,
		Fields: []form.Field{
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
) form.Field {
	chosen := where.Worktree
	if mode == modeImport {
		chosen = where.Import
	}
	return form.Field{
		ID:       fieldWhere,
		Label:    labelWhere,
		Required: true,
		Default:  pointer(string(chosen)),
		Kind: form.FieldKind{
			Type: form.FieldSelect,
			Options: choice.OptionsSource{Fixed: []choice.Choice{
				{Value: string(where.Worktree), Label: worktreeLabel(branch), Enabled: true},
				{Value: string(where.NewBranch), Label: labelNewBranch, Enabled: true},
				{Value: string(where.Import), Label: labelImport, Enabled: true},
			}},
		},
	}
}

func nameField() form.Field {
	return form.Field{
		ID:          fieldName,
		Label:       labelName,
		Kind:        form.FieldKind{Type: form.FieldText},
		Placeholder: pointer(placeholderName),
		ShowIf:      &form.ShowIf{Field: fieldWhere, Value: string(where.NewBranch)},
	}
}

func remoteField() form.Field {
	return form.Field{
		ID:          fieldRemote,
		Label:       labelRemote,
		Required:    true,
		Placeholder: pointer(placeholderRemote),
		Kind: form.FieldKind{
			Type:    form.FieldSelect,
			Options: choice.OptionsSource{FromAction: remoteBranchesAction},
		},
		ShowIf: &form.ShowIf{Field: fieldWhere, Value: string(where.Import)},
	}
}

func lockField() form.Field {
	return form.Field{
		ID:     fieldLock,
		Label:  labelLock,
		Kind:   form.FieldKind{Type: form.FieldToggle},
		ShowIf: &form.ShowIf{Field: fieldWhere, Value: string(where.Import)},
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
