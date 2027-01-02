import { useStore } from 'zustand'
import { NO_DRAFT, type DraftTarget } from '@/entries/document/draft-target'
import type { EntityState } from '@/core/entities/entity/entity-state'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { Folder } from '@/core/entities/wire/folder'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { useMention } from '@/features/agent/hooks/prompt-assist/use-mention'
import type { MentionItem } from '@/features/agent/hooks/prompt-assist/mention-item'
import { useHostDotState } from '@/features/hosts/components/use-host-status'
import { hostIsUnreachable } from '@/features/hosts/lib/probe/host-tone'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

const GAPS = {
  noPlace: 'Choose a place to mention its files and threads.',
  away: 'Your computer can’t be reached. Files and threads show once it answers.',
  noThread: 'This folder’s files can be listed once it has a thread.',
} as const

function foldersUp(
  s: EntityState,
  hostId: string,
  id: string,
  seen: ReadonlySet<string> = new Set(),
): Folder[] {
  const at = s.byKind.folder[entityKey(hostId, id)]?.data
  if (!at || seen.has(at.id)) return []
  return [at, ...foldersUp(s, hostId, at.parentId ?? '', new Set([...seen, at.id]))]
}

function threadIn(s: EntityState, hostId: string, folderId: string): string {
  const held = Object.entries(s.byKind.thread).find(
    ([key, { data }]) => splitHostKey(key).hostId === hostId && data.folderId === folderId,
  )
  return held?.[1].data.thread ?? ''
}

function filesKey(s: EntityState, hostId: string, target: DraftTarget): string {
  if (target.parentThreadId) return target.parentThreadId
  const branch = foldersUp(s, hostId, target.folderId).find((folder) => folder.path)
  if (!branch) return target.spaceId
  return branch.forThread ?? threadIn(s, hostId, branch.id)
}

interface PlaceMentionInput {
  paneId: string
  draftId: string
  hostId: string
  editor: () => ChatMarkdownEditorHandle | null
}

function usePlace({ paneId, hostId }: PlaceMentionInput) {
  const target = useStore(windowPaneStore, (s) => s.panes[paneId]?.draft ?? NO_DRAFT)
  const key = useStore(entityStore, (s) => filesKey(s, hostId, target))
  const isAway = hostIsUnreachable(useHostDotState(hostId))
  const { spaceId } = target
  if (!spaceId) return { spaceId, key: '', gap: 'noPlace' as const }
  if (isAway) return { spaceId, key: '', gap: 'away' as const }
  return { spaceId, key, gap: key ? undefined : ('noThread' as const) }
}

export function usePlaceMention(input: PlaceMentionInput) {
  const { draftId, editor } = input
  const { spaceId, key, gap } = usePlace(input)
  const reason = gap && GAPS[gap]
  const mention = useMention(key, draftId)
  const listed = reason ? undefined : mention
  const picker = {
    open: mention.open,
    items: listed?.items ?? [],
    highlighted: listed?.highlighted,
    close: mention.close,
    move: mention.move,
  }

  const noteShape = (shape: ComposerShape) => mention.noteQuery(shape.mentionQuery)
  const pick = (item: Pick<MentionItem, 'insertText' | 'threadId'>) =>
    editor()?.completeMention(mention.accept(item))
  const offerFiles = () => editor()?.insertTrigger('@')
  const offerThreads = () => {
    mention.offerThreads()
    editor()?.insertTrigger('@')
  }

  return {
    spaceId,
    key,
    gap,
    mention,
    reason,
    picker,
    noteShape,
    pick,
    offerFiles,
    offerThreads,
  }
}
