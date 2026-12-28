package command

const (
	noColorFlag     = "--no-color"
	noExternalFlag  = "--no-ext-diff"
	oldSideFlag     = "--src-prefix=a/"
	newSideFlag     = "--dst-prefix=b/"
	submoduleFlag   = "--submodule=short"
	usualOrderFlag  = "-O/dev/null"
	emptySide       = "/dev/null"
	startAtFlag     = "--skip-to="
	patchFlagsCount = 12
)

func Patch(
	context string,
	ref string,
	specs ...string,
) (
	args []string,
) {
	args = make([]string, 0, patchFlagsCount+len(specs))
	args = append(args, DiffOp, RenameFlag, context, noColorFlag, noExternalFlag)
	args = append(args, oldSideFlag, newSideFlag, submoduleFlag, usualOrderFlag, ref, PathsFollow)
	return append(args, specs...)
}

func PatchOfNew(path string) []string {
	return []string{
		DiffOp, NoIndexFlag, ContextFlag, noColorFlag, noExternalFlag, oldSideFlag, newSideFlag,
		PathsFollow, emptySide, path,
	}
}

func PatchFrom(
	path string,
	ref string,
) (
	args []string,
) {
	args = Patch(ContextFlag, ref)
	if path == "" {
		return args
	}
	return append([]string{args[0], startAtFlag + path}, args[1:]...)
}

func NamesAndStatus(ref string) []string {
	return []string{DiffOp, NameStatusFlag, RenameFlag, NulFlag, usualOrderFlag, ref, PathsFollow}
}
