import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { shellItemId } from '@/features/agent/stores/item/transcript-items'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { ShellItem } from '@/features/agent/stores/item/work/shell-item'

type ShellRow = LedgerRow<'shell'>

const SHELL = 'shell'
const RUNNING = 'running'

function startShell(fold: FeedFold, row: ShellRow, id: string) {
  const { kind, command, label, cwd, ref, persistent, timeoutMs, shellId } = row.body
  fold.put({
    kind: SHELL,
    shellKind: kind ?? SHELL,
    shellId,
    id,
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    command: command ?? '',
    label: label ?? '',
    cwd,
    ref,
    persistent,
    timeoutMs,
    status: RUNNING,
    startedAt: row.at,
  })
  fold.set('shells', [...fold.facts.shells, id])
}

function updateRunningShell(fold: FeedFold, row: ShellRow, known: ShellItem) {
  const { phase } = row.body
  if (phase === 'note') {
    fold.put({ ...known, tail: row.body.tail ?? known.tail })
    return
  }
  if (phase === 'stopping') {
    fold.put({ ...known, stopping: true })
    return
  }
  if (phase !== 'end' || !row.body.status) return
  const { status, exitCode, tail, summary } = row.body
  fold.put({
    ...known,
    status,
    exitCode,
    tail: tail ?? known.tail,
    summary,
    endedAt: row.at,
  })
}

export function applyShell(fold: FeedFold, row: ShellRow) {
  const id = shellItemId(row.body.shellId)
  const known = fold.item<ShellItem>(id)
  if (row.body.phase === 'start' && !known) {
    startShell(fold, row, id)
    return
  }
  if (known?.status === RUNNING) updateRunningShell(fold, row, known)
}

export function stopShells(fold: FeedFold, row: LedgerRow) {
  for (const id of fold.facts.shells) {
    const shell = fold.item<ShellItem>(id)
    if (shell?.status === RUNNING) fold.put({ ...shell, status: 'stopped', endedAt: row.at })
  }
}

export function shellsOf(feed: ChatFeed): ShellItem[] {
  return feed.facts.shells.map((id) => feed.items.get(id) as ShellItem)
}
