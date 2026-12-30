import { useStore } from 'zustand'
import { entityStore } from '@/core/entities/entity/entity-store'
import type { Folder } from '@/core/entities/wire/folder'
import type { Thread } from '@/core/entities/wire/thread'
import { entityKey } from '@/core/stream/scope/host-scope'
import { NO_DRAFT } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { folderMark } from '@/features/window/space-rows/row-decorations'
import { qualify } from '@/lib/host/host-path'
import { useResolvedHost } from '@/lib/host/host-resolve'
import type { SlotFlow } from '@/sdk/slot/slot-flow'

type Badge = NonNullable<SlotFlow['badge']> & { picture?: string }

const THREAD_ICON = 'chats-circle'
const FOLDER_ICON = 'folder'

function threadBadge(thread: Thread | undefined): Badge | null {
  return thread ? { icon: THREAD_ICON, label: thread.title } : null
}

function folderBadge(folder: Folder | undefined, hostId: string): Badge | null {
  const label = folder?.style.label
  if (!folder || !label) return null
  const mark = folderMark(folder)
  if (mark?.kind === 'image') {
    return { icon: FOLDER_ICON, label, picture: qualify(hostId, mark.value) }
  }
  return { icon: mark?.value ?? FOLDER_ICON, label }
}

export function useRowBadge(paneId: string): Badge | null {
  const target = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft ?? NO_DRAFT)
  const hostId = useResolvedHost({ projectId: target.spaceId }) ?? ''
  const threadKey = entityKey(hostId, target.parentThreadId)
  const folderKey = entityKey(hostId, target.folderId)
  const thread = useStore(entityStore, (state) => state.byKind.thread[threadKey]?.data)
  const folder = useStore(entityStore, (state) => state.byKind.folder[folderKey]?.data)
  return target.parentThreadId ? threadBadge(thread) : folderBadge(folder, hostId)
}
