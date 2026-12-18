import { createdInstant } from '@/lib/store/created-instant'
import type { Chat } from '@/core/entities/chat/chat'
import type { Folder } from '@/core/entities/sidebar/folder'
import type { ChatDto } from '@/lib/dto/chat/chat-dto'
import type { FolderDto } from '@/lib/dto/folder-dto'

export function toSidebarFolder(folder: FolderDto): Folder {
  return {
    id: folder.id,
    parentId: folder.parentId || undefined,
    name: folder.name,
    order: folder.order ?? 0,
    createdAt: folder.createdAt,
  }
}

export function toSidebarChat(chat: ChatDto): Chat {
  return {
    id: chat.id,
    type: chat.type,
    parentId: chat.parentId || undefined,
    workspaceId: chat.workspaceId || undefined,
    title: chat.title,
    order: chat.order ?? 0,
    createdAt: chat.createdAt,
  }
}

const NO_ORDER = Number.MAX_SAFE_INTEGER

function compareByPlacement(
  a: { id: string; order?: number; createdAt?: string },
  b: { id: string; order?: number; createdAt?: string },
): number {
  const byOrder = (a.order ?? NO_ORDER) - (b.order ?? NO_ORDER)
  if (byOrder !== 0) return byOrder
  const byCreated = createdInstant(a.createdAt) - createdInstant(b.createdAt)
  if (byCreated !== 0) return byCreated
  return a.id < b.id ? -1 : a.id > b.id ? 1 : 0
}

export function sortByPlacement<T extends { id: string; order?: number; createdAt?: string }>(
  rows: readonly T[],
): T[] {
  return [...rows].sort(compareByPlacement)
}
