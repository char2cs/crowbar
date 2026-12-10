package snapshot

import "fmt"

const handoffTurns = 20

func handoffWindow[T any](
	threadID string,
	rows []T,
	pin int,
) (
	head []T,
	note string,
	recent []T,
) {
	total := len(rows)
	if total <= handoffTurns {
		return nil, "", rows
	}
	size := handoffTurns
	if pin >= 0 && pin <= total-size {
		head, size = rows[pin:pin+1], size-1
	}
	start := total - size
	note = fmt.Sprintf(
		"[%d earlier turns are omitted here; below are the most recent %d of %d. "+
			"Call get_chat_log with chatId=%q to read them.]\n\n",
		start-len(head), size, total, threadID,
	)
	return head, note, rows[start:]
}
