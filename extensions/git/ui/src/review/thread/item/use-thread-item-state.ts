import { useState } from 'react'
import type { PendingDelete } from './pending-delete'

interface ThreadItemHandlers {
  threadId: string
  onEditMessage?(threadId: string, messageId: string, body: string): Promise<unknown>
  onDeleteMessage?(threadId: string, messageId: string): Promise<unknown>
  onDeleteThread?(threadId: string): Promise<unknown>
}

async function removeTarget(handlers: ThreadItemHandlers, target: PendingDelete): Promise<void> {
  const { threadId, onDeleteThread, onDeleteMessage } = handlers
  if (target.isRoot) {
    await onDeleteThread?.(threadId)
    return
  }
  await onDeleteMessage?.(threadId, target.messageId)
}

async function trySubmit(task: Promise<unknown> | undefined): Promise<boolean> {
  try {
    await task
    return true
  } catch {
    return false
  }
}

export function useThreadItemState(handlers: ThreadItemHandlers) {
  const [editingId, setEditingId] = useState<string | null>(null)
  const [pendingDelete, setPendingDelete] = useState<PendingDelete | null>(null)

  const submitEdit = async (messageId: string, body: string) => {
    const edited = await trySubmit(handlers.onEditMessage?.(handlers.threadId, messageId, body))
    if (edited) setEditingId(null)
  }

  const confirmDelete = async () => {
    if (!pendingDelete) return
    setPendingDelete(null)
    await removeTarget(handlers, pendingDelete)
  }

  return { editingId, setEditingId, pendingDelete, setPendingDelete, submitEdit, confirmDelete }
}
