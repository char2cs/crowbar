package record

func Decide(
	installed *Record,
	offered Candidate,
) (
	outcome Outcome,
	err error,
) {
	if offered.ID == ReservedID {
		return "", Reserved{ID: offered.ID}
	}
	if offered.Compat == CompatNeedsNewer {
		return "", NeedsNewer{ID: offered.ID}
	}
	if installed == nil || !installed.hasRelease() {
		return OutcomeInstall, nil
	}
	return decideAgainst(installed.Current, offered.Release)
}

func decideAgainst(
	current Release,
	offered Release,
) (
	outcome Outcome,
	err error,
) {
	switch current.Version.Compare(offered.Version) {
	case 0:
		return decideSameVersion(current, offered)
	case 1:
		return "", Downgrade{Installed: current.Version, Offered: offered.Version}
	default:
		return OutcomeUpdate, nil
	}
}

func decideSameVersion(
	current Release,
	offered Release,
) (
	outcome Outcome,
	err error,
) {
	if current.Digest == offered.Digest {
		return OutcomeAlreadyInstalled, nil
	}
	return "", DigestMismatch{Version: current.Version}
}
