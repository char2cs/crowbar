package witbind

import (
	"fmt"
	"strings"
)

func genEmitRecord(
	w *genWriter,
	layout *genLayout,
	e *genEntry,
) {
	members := genMembersOf(layout, e.Type)
	if e.Lift {
		w.function(genSigLiftFlat, e, genMemberLines(members, genLiftFlatLine)+genReturnVNil)
		w.function(genSigLoadMem, e, genMemberLines(members, genLoadMemLine)+genReturnVNil)
	}
	if e.Lower {
		w.function(genSigLowerFlat, e, genMemberLines(members, genLowerFlatLine)+genReturnNil)
		w.function(genSigStoreMem, e, genMemberLines(members, genStoreMemLine)+genReturnNil)
	}
}

func genMemberLines(
	members []genMember,
	line func(genMember) string,
) string {
	var builder strings.Builder
	for _, member := range members {
		builder.WriteString(line(member))
	}
	return builder.String()
}

func genLiftFlatLine(member genMember) string {
	return fmt.Sprintf(genFieldLiftFlat, member.Go, member.Key)
}

func genLoadMemLine(member genMember) string {
	return fmt.Sprintf(genFieldLoadMem, member.Go, member.Key, member.Offset)
}

func genLowerFlatLine(member genMember) string {
	return fmt.Sprintf(genFieldLowerFlat, member.Key, member.Go)
}

func genStoreMemLine(member genMember) string {
	return fmt.Sprintf(genFieldStoreMem, member.Key, member.Offset, member.Go)
}
