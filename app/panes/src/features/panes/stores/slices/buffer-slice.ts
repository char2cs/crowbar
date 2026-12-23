import type { StateCreator } from 'zustand'
import type { WindowPaneState } from '../window-pane-state'
import type { BrowserContent } from '@/features/panes/types/content/browser-content'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import type { ClosedBuffer } from '@/features/panes/types/view/closed-buffer'
import type { PendingClose } from '@/features/panes/types/view/pending-close'
import type { OpenEditorTabSpec } from '@/features/panes/types/editor/open-editor-tab-spec'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import { EDITOR_CONSTANTS } from '@/features/editor/lib/constants'
import {
  disposeBuffers,
  releaseUnreferencedBuffers,
} from '@/features/panes/lib/buffer/buffer-release'
import { placeTab } from './pane-actions/editor-tab-actions'
import { findOpenBuffer, ownerOf, specWorkspaceId } from './find-open-buffer'
import { newBuffer } from './new-buffer'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { documentRefOf } from '@/features/editor/documents/document-ref'
import { nanoid } from 'nanoid'
import { patchExtensionPage } from '@/features/extension-page/content/page-type'
import type { ExtensionPagePatch } from '@/features/extension-page/content/extension-page-patch'
import { report } from '@/lib/errors/report'
import { browserTabName } from '@/features/browser/lib/browser-tab-name'
import type { BufferActions } from './buffer-actions'
import type { DocumentRef } from '@/lib/api/document/documents'

const TERMINAL = 'terminal'
const AUTO_EVICTION_PROTECTED: readonly PaneContent['type'][] = [TERMINAL]

export interface BufferSlice {
  buffers: PaneContent[]
  closedBuffersHistory: ClosedBuffer[]
  pendingClose: PendingClose | null
  maxOpenTabs: number
  bufferActions: BufferActions
}

type SliceCreator = StateCreator<WindowPaneState, [['zustand/immer', never]], [], BufferSlice>
type SliceSet = Parameters<SliceCreator>[0]
type SliceGet = Parameters<SliceCreator>[1]
type OpenOptions = { paneId?: string; replaceTabId?: string }

function replaceExistingTab(
  set: SliceSet,
  existing: PaneContent,
  paneId: string,
  replaceTabId: string,
): string {
  let released: PaneContent[] = []
  set((state) => {
    placeTab(state, paneId, existing.id, { replaces: replaceTabId })
    released = releaseUnreferencedBuffers(state)
  })
  disposeBuffers(released)
  return existing.id
}

function focusExistingTab(get: SliceGet, existing: PaneContent, paneId: string): string {
  const { paneActions } = get()
  const owner =
    existing.type === TERMINAL ? paneActions.getPaneByEditorTabId(existing.id) : undefined
  if (!owner) {
    paneActions.addEditorTabToPane(paneId, existing)
    return existing.id
  }
  paneActions.setActivePane(owner.id)
  paneActions.activateEditorTabInPane(owner.id, existing.id)
  return existing.id
}

function isEvictable(buffer: PaneContent): boolean {
  const unsavedEditor = isEditorContent(buffer) && buffer.isDirty
  return !buffer.isPinned && !AUTO_EVICTION_PROTECTED.includes(buffer.type) && !unsavedEditor
}

function removeFromEveryPane(get: SliceGet, bufferId: string): void {
  const holders = Object.values(get().panes).filter((pane) => pane.editorTabIds.includes(bufferId))
  for (const pane of holders) get().paneActions.removeEditorTabFromPane(pane.id, bufferId)
}

function evictOverCap(get: SliceGet, workspaceId: string): void {
  const settingCap = useSettingsStore.getState().settings.maxOpenTabs
  const cap = settingCap > 0 ? Math.min(get().maxOpenTabs, settingCap) : get().maxOpenTabs
  const workspaceBuffers = get().buffers.filter((b) => b.workspaceId === workspaceId)
  if (workspaceBuffers.length < cap) return
  const evictee = workspaceBuffers.find(isEvictable)
  if (evictee) removeFromEveryPane(get, evictee.id)
}

function insertBuffer(
  set: SliceSet,
  buffer: PaneContent,
  placement: { paneId: string; preview: boolean; replaceTabId?: string },
): boolean {
  let placed = false
  let released: PaneContent[] = []
  const options = { preview: placement.preview, replaces: placement.replaceTabId }
  set((state) => {
    state.buffers.push(buffer)
    placed = placeTab(state, placement.paneId, buffer.id, options)
    if (!placed) state.buffers.pop()
    if (placed && placement.replaceTabId) released = releaseUnreferencedBuffers(state)
  })
  disposeBuffers(released)
  return placed
}

function replacementTarget(
  existing: PaneContent | undefined,
  replaceTabId: string | undefined,
): string | undefined {
  if (existing?.type === TERMINAL) return undefined
  return existing ? replaceTabId : undefined
}

function repatchedTo(patch: ExtensionPagePatch) {
  return (buffer: PaneContent): void => {
    if (buffer.type === 'extensionPage') patchExtensionPage(buffer, patch)
  }
}

function openContent(
  set: SliceSet,
  get: SliceGet,
  spec: OpenEditorTabSpec,
  opts: OpenOptions,
): string {
  const paneId = opts.paneId ?? get().activePaneId
  const workspaceId = specWorkspaceId(spec)
  const existing = findOpenBuffer(get().buffers, spec, get().panes[paneId]?.editorTabIds ?? [])
  const replaceTabId = replacementTarget(existing, opts.replaceTabId)
  if (existing && spec.type === 'extensionPage') {
    patchBuffer(set, existing.id, repatchedTo({ params: spec.params }))
  }
  if (existing && replaceTabId) return replaceExistingTab(set, existing, paneId, replaceTabId)
  if (existing) return focusExistingTab(get, existing, paneId)

  evictOverCap(get, workspaceId)
  const id = nanoid()
  const terminalCount = get().buffers.filter((b) => b.type === TERMINAL).length
  const buffer = newBuffer(spec, id, workspaceId, terminalCount)
  const preview = spec.type === 'editor' && !!spec.isPreview
  const placed = insertBuffer(set, buffer, { paneId, preview, replaceTabId: opts.replaceTabId })
  return placed ? id : ''
}

function patchBuffer(set: SliceSet, id: string, patch: (buffer: PaneContent) => void): void {
  set((state) => {
    const buffer = state.buffers.find((b) => b.id === id)
    if (buffer) patch(buffer)
  })
}

function renamedTo(name: string) {
  return (buffer: PaneContent): void => {
    buffer.name = name
  }
}

function reboundTo(doc: DocumentRef, name: string) {
  return (buffer: PaneContent): void => {
    if (!isEditorContent(buffer)) return
    buffer.authority = doc.authority
    buffer.path = doc.path
    buffer.workspaceId = ownerOf(doc)
    buffer.name = name
    buffer.isVirtual = false
  }
}

function navigateTo(buffer: BrowserContent, url: string | undefined): void {
  if (url === undefined || url === buffer.url) return
  buffer.url = url
  buffer.title = undefined
}

function locatedAt(patch: { url?: string; title?: string; loading?: boolean }) {
  return (buffer: PaneContent): void => {
    if (buffer.type !== 'browser') return
    navigateTo(buffer, patch.url)
    if (patch.title !== undefined) buffer.title = patch.title
    if (patch.loading !== undefined) buffer.loading = patch.loading
    buffer.name = browserTabName(buffer.title, buffer.url)
  }
}

const pin = (buffer: PaneContent): void => {
  buffer.isPinned = true
}

const unpin = (buffer: PaneContent): void => {
  buffer.isPinned = false
}

const settled = (buffer: PaneContent): void => {
  buffer.isPreview = false
}

function pendingCloseOf(pc: PendingClose | null) {
  return (state: WindowPaneState): void => {
    state.pendingClose = pc
  }
}

function clearPendingClose(state: WindowPaneState): void {
  state.pendingClose = null
}

function dropOldestClosed(state: WindowPaneState): void {
  state.closedBuffersHistory.shift()
}

function releaseAll(set: SliceSet): void {
  let released: PaneContent[] = []
  set((state) => {
    released = releaseUnreferencedBuffers(state)
  })
  disposeBuffers(released)
}

function reopenLastClosedBuffer(set: SliceSet, get: SliceGet): void {
  const entry = get().closedBuffersHistory[0]
  if (!entry) return
  set(dropOldestClosed)
  void import('@/features/editor/documents/open/open-document')
    .then(({ openDocument }) => openDocument(documentRefOf(entry)))
    .catch((err: unknown) => report(err, { action: 'Reopen the closed tab' }))
}

function confirmPendingClose(set: SliceSet, get: SliceGet): void {
  const pc = get().pendingClose
  if (!pc) return
  set(clearPendingClose)
  get().paneActions.removeEditorTabFromPane(pc.paneId, pc.bufferId)
  get().bufferActions.closeBuffer(pc.bufferId)
}

function closeBuffer(set: SliceSet, get: SliceGet, id: string): void {
  const stillShown = Object.values(get().panes).some((pane) => pane.editorTabIds.includes(id))
  if (!stillShown) releaseAll(set)
}

function promotePreview(set: SliceSet, get: SliceGet, id: string): void {
  if (!get().buffers.some((b) => b.id === id)) return
  patchBuffer(set, id, settled)
  get().paneActions.clearEditorTabPreviewEverywhere()
}

function createBufferActions(set: SliceSet, get: SliceGet): BufferActions {
  return {
    openContent: (spec, opts = {}) => openContent(set, get, spec, opts),
    closeBuffer: (id) => closeBuffer(set, get, id),
    renameBuffer: (id, name) => patchBuffer(set, id, renamedTo(name)),
    patchExtensionPage: (id, patch) => patchBuffer(set, id, repatchedTo(patch)),
    rebindEditorBuffer: (id, doc, name) => patchBuffer(set, id, reboundTo(doc, name)),
    setBrowserLocation: (id, patch) => patchBuffer(set, id, locatedAt(patch)),
    pinBuffer: (id) => patchBuffer(set, id, pin),
    unpinBuffer: (id) => patchBuffer(set, id, unpin),
    promotePreview: (id) => promotePreview(set, get, id),
    getBufferById: (id) => get().buffers.find((b) => b.id === id),
    reopenLastClosedBuffer: () => reopenLastClosedBuffer(set, get),
    setPendingClose: (pc) => set(pendingCloseOf(pc)),
    confirmPendingClose: () => confirmPendingClose(set, get),
  }
}

export const createBufferSlice: SliceCreator = (set, get) => ({
  buffers: [],
  closedBuffersHistory: [],
  pendingClose: null,
  maxOpenTabs: EDITOR_CONSTANTS.MAX_OPEN_TABS,
  bufferActions: createBufferActions(set, get),
})
