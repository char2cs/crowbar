import { current, isDraft } from 'immer'
import type { BufferOwnershipState } from './buffer-ownership-state'
import {
  isEditorContent,
  isPersistableContent,
  type PaneContent,
} from '@/features/panes/types/content/pane-content'
import type { ClosedBuffer } from '@/features/panes/types/view/closed-buffer'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import type { TerminalContent } from '@/features/panes/types/content/terminal-content'
import { EDITOR_CONSTANTS } from '@/features/editor/config/constants'
import { documentRefOf, documentUri } from '@/features/editor/documents/registry/document-ref'
import { clearDraft } from '@/features/editor/documents/registry/draft-store'
import { getEditorHost } from '@/features/editor/host/editor-host'
import { useMarkdownViewStore } from '@/features/editor/markdown/plate/view/markdown-view-store'
import { reportBackground } from '@/lib/errors/report'
import { browserApi } from '@/lib/browser/browser-bridge'
import { useWebviewRegistryStore } from '@/features/browser/stores/webview-registry-store'

function referencedIds(state: BufferOwnershipState): Set<string> {
  const ids = Object.values(state.panes).flatMap((pane) => pane.editorTabIds)
  return new Set(ids)
}

function closedBufferOf(buf: EditorContent): ClosedBuffer {
  return {
    authority: buf.authority,
    path: buf.path ?? '',
    name: buf.name,
    isPinned: buf.isPinned ?? false,
    workspaceId: buf.workspaceId,
  }
}

function recordClosed(history: ClosedBuffer[], released: readonly PaneContent[]): void {
  for (const buf of released.filter(isPersistableContent)) history.unshift(closedBufferOf(buf))
  if (history.length > EDITOR_CONSTANTS.MAX_CLOSED_BUFFERS_HISTORY) {
    history.length = EDITOR_CONSTANTS.MAX_CLOSED_BUFFERS_HISTORY
  }
}

export function releaseUnreferencedBuffers(state: BufferOwnershipState): PaneContent[] {
  if (!Array.isArray(state.buffers) || state.buffers.length === 0) return []
  const referenced = referencedIds(state)
  const released: PaneContent[] = []
  const kept: PaneContent[] = []
  for (const buf of state.buffers) (referenced.has(buf.id) ? kept : released).push(buf)
  if (released.length === 0) return released
  state.buffers = kept
  const detached = released.map((buf) => (isDraft(buf) ? current(buf) : buf))
  if (Array.isArray(state.closedBuffersHistory)) recordClosed(state.closedBuffersHistory, released)
  return detached
}

function releaseDocumentOf(buf: PaneContent): void {
  if (!isEditorContent(buf) || !buf.path) return
  getEditorHost()?.documents.release(documentUri(documentRefOf(buf)))
}

function stopTerminalOf(buf: PaneContent): void {
  if (buf.type !== 'terminal') return
  const { sessionId, workspaceId } = buf as TerminalContent
  void stopTerminal(sessionId, workspaceId).catch((err: unknown) =>
    reportBackground(err, { action: 'Stop the closed terminal' }),
  )
}

function closeBrowserOf(buf: PaneContent): void {
  const webview =
    buf.type === 'browser' ? useWebviewRegistryStore.getState().unregister(buf.id) : undefined
  if (!webview) return
  void webview
    .then(() => browserApi.close(buf.id))
    .catch((err: unknown) => reportBackground(err, { action: 'Close the browser tab' }))
}

export function disposeBuffers(released: readonly PaneContent[]): void {
  for (const buf of released) {
    stopTerminalOf(buf)
    releaseDocumentOf(buf)
    closeBrowserOf(buf)
    if (isEditorContent(buf) && buf.path) clearDraft(documentUri(documentRefOf(buf)))
    useMarkdownViewStore.getState().clearView(buf.id)
  }
}

async function stopTerminal(sessionId: string, workspaceId: string): Promise<void> {
  const [{ killTerminalSession }, { clearReconnect }] = await Promise.all([
    import('@/features/terminal/lib/session/kill-terminal-session'),
    import('@/features/terminal/lib/session/terminal-reconnect-map'),
  ])
  clearReconnect(workspaceId, sessionId)
  await killTerminalSession(sessionId)
}
