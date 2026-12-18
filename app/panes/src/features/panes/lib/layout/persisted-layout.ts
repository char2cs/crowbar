import { PANE_CONTENT_TYPES } from '@/features/panes/types/editor/editor-tab-content-type'
import { hasUnsavedEdits, type PaneContent } from '@/features/panes/types/content/pane-content'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { workspaceRef } from '@/lib/api/document/documents'
import { documentRefOf, documentUri } from '@/features/editor/documents/registry/document-ref'
import type { EditorDraft } from '@/lib/persistence/editor-draft'
import type { PersistablePane } from '@/features/panes/types/layout/persistable-pane'
import type { Snapshot } from '@/features/panes/types/layout/snapshot'
import type { WorkspaceLayout } from '@/features/panes/types/layout/workspace-layout'

const WEBVIEW_ID = /^[A-Za-z0-9_-]+$/
const EDITOR = 'editor'
const isString = (value: unknown): value is string => typeof value === 'string'

function isRestorable(buffer: PaneContent): boolean {
  if (!PANE_CONTENT_TYPES.has(buffer.type)) return false
  return buffer.type !== 'browser' || (WEBVIEW_ID.test(buffer.id) && isString(buffer.url))
}

function withoutTransient(buffer: PaneContent): PaneContent {
  if (buffer.type === EDITOR && buffer.unavailable) {
    const { unavailable: _reason, ...kept } = buffer
    return kept
  }
  if (buffer.type !== 'browser' || !('loading' in buffer)) return buffer
  const rest = { ...buffer }
  delete rest.loading
  return rest
}

export function toPersistedBuffers(buffers: PaneContent[]): PaneContent[] {
  return buffers.map(withoutTransient)
}

interface Adoption {
  adoptInto: string
  keepUnlisted?: boolean
}

function keepKnownTabs<P extends PersistablePane>(
  source: Record<string, P>,
  knownIds: ReadonlySet<string>,
): Record<string, P> {
  const entries = Object.entries(source).map(([paneId, pane]) => {
    const editorTabIds = pane.editorTabIds.filter((id) => knownIds.has(id))
    return [paneId, { ...pane, editorTabIds }]
  })
  return Object.fromEntries(entries)
}

function withAdoptedTabs<P extends PersistablePane>(
  panes: Record<string, P>,
  adoptInto: string,
  adopted: readonly PaneContent[],
): Record<string, P> {
  const pane = panes[adoptInto]
  const editorTabIds = [...pane.editorTabIds, ...adopted.map((b) => b.id)]
  return { ...panes, [adoptInto]: { ...pane, editorTabIds } }
}

function activeTabOf(pane: PersistablePane): string | null {
  const { activeEditorTabId, editorTabIds } = pane
  if (activeEditorTabId && editorTabIds.includes(activeEditorTabId)) return activeEditorTabId
  return editorTabIds[0] ?? null
}

function settleActiveTabs<P extends PersistablePane>(panes: Record<string, P>): Record<string, P> {
  const entries = Object.entries(panes).map(([paneId, pane]) => {
    return [paneId, { ...pane, activeEditorTabId: activeTabOf(pane) }]
  })
  return Object.fromEntries(entries)
}

export function validateLoadedBuffers<P extends PersistablePane, T extends Snapshot<P>>(
  snapshot: T,
  { adoptInto, keepUnlisted = false }: Adoption,
): T {
  const known = snapshot.buffers.flatMap((b) => (isRestorable(b) ? [withoutTransient(b)] : []))
  const tabbed = keepKnownTabs<P>(snapshot.panes, new Set(known.map((b) => b.id)))
  const listed = new Set(Object.values(tabbed).flatMap((pane) => pane.editorTabIds))
  const adopted = known.filter(
    (b) => !listed.has(b.id) && (keepUnlisted || hasUnsavedEdits(b)) && tabbed[adoptInto],
  )
  const adoptedPanes = adopted.length > 0 ? withAdoptedTabs(tabbed, adoptInto, adopted) : tabbed
  for (const b of adopted) listed.add(b.id)
  const buffers = known.filter((b) => listed.has(b.id))
  return { ...snapshot, buffers, panes: settleActiveTabs(adoptedPanes) }
}

function upgradeLegacyBuffer(buffer: PaneContent): PaneContent {
  const saved = buffer as unknown as Record<string, unknown>
  if (saved.type === EDITOR && !saved.authority)
    return { ...buffer, authority: 'workspace' } as unknown as PaneContent
  const isPreview = saved.type === 'markdownPreview' || saved.type === 'htmlPreview'
  if (!isPreview || saved.source) return buffer
  const { sourceFilePath, ...rest } = saved
  const path = isString(sourceFilePath) ? sourceFilePath : ''
  return { ...rest, source: workspaceRef(buffer.workspaceId, path) } as unknown as PaneContent
}

export function upgradeLegacyBuffers(buffers: PaneContent[]): PaneContent[] {
  return buffers.map(upgradeLegacyBuffer)
}

export function splitLegacyEditorContent(layout: WorkspaceLayout): {
  layout: WorkspaceLayout
  drafts: EditorDraft[]
} {
  if (!layout.buffers) return { layout, drafts: [] }
  const drafts: EditorDraft[] = []
  const buffers = layout.buffers.map((buffer) => {
    if (buffer.type !== EDITOR) return buffer
    const {
      content,
      savedContent,
      tokens: _tokens,
      fileMissing: _fileMissing,
      ...kept
    } = buffer as EditorContent & {
      content?: unknown
      savedContent?: unknown
      tokens?: unknown
      fileMissing?: unknown
    }
    if (!isString(content) || content === savedContent) return kept
    const uri = documentUri(documentRefOf(kept))
    const savedText = isString(savedContent) ? savedContent : ''
    drafts.push({ uri, text: content, savedText, updatedAt: layout.updatedAt })
    return { ...kept, isDirty: true }
  })
  return { layout: { ...layout, buffers }, drafts }
}
