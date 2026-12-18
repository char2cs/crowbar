import { isEditorContent } from '@/features/panes/types/content/pane-content'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { documentRefOf, documentUri } from '@/features/editor/documents/registry/document-ref'
import { getEditorHost } from '@/features/editor/host/editor-host'
import { removePane } from '@/features/panes/lib/view/view-ops'
import { focusPane, touchPane } from '@/features/panes/lib/view/view-state'
import { isPaneEmpty } from '@/features/panes/lib/view/view-selectors'
import type { PaneActions } from '@/features/panes/types/pane/pane-actions'
import type { PaneGet } from '@/features/panes/types/pane/pane-get'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { PaneSet } from '@/features/panes/types/pane/pane-set'
import {
  paneCanSafelyLoseLastTab,
  syncSoleEditorTabCloseability,
} from '../sole-editor-tab-closeability'
import type { WindowPaneState } from '../../window-pane-state'

type EditorTabActions = Pick<
  PaneActions,
  | 'activateEditorTabInPane'
  | 'activateChatInPane'
  | 'addEditorTabToPane'
  | 'removeEditorTabFromPane'
  | 'moveEditorTabToPane'
  | 'replaceEditorTab'
  | 'setEditorTabPreview'
  | 'pinEditorTab'
  | 'unpinEditorTab'
  | 'lockPane'
  | 'unlockPane'
  | 'reorderEditorTabs'
  | 'clearEditorTabPreviewEverywhere'
  | 'switchToNextEditorTab'
  | 'switchToPreviousEditorTab'
>

interface PlaceOptions {
  preview?: boolean
  replaces?: string
}

interface TabMove {
  tabId: string
  fromPaneId: string
  toPaneId: string
}

const NEXT_TAB = 1
const PREVIOUS_TAB = -1

function insertTabId(pane: PaneGroup, tabId: string, slot: number): void {
  if (pane.editorTabIds.includes(tabId)) return
  if (slot >= 0) {
    pane.editorTabIds.splice(slot, 0, tabId)
    return
  }
  pane.editorTabIds.push(tabId)
}

function markPreview(state: WindowPaneState, pane: PaneGroup, tabId: string): void {
  if (!Array.isArray(state.buffers)) return
  const inPane = new Set(pane.editorTabIds)
  for (const buf of state.buffers) if (inPane.has(buf.id)) buf.isPreview = buf.id === tabId
}

export function placeTab(
  state: WindowPaneState,
  paneId: string,
  tabId: string,
  options: PlaceOptions = {},
): boolean {
  const pane = state.panes[paneId]
  if (!pane) return false
  if (Array.isArray(state.buffers) && !state.buffers.some((b) => b.id === tabId)) return false
  const { preview, replaces } = options
  const hadEditorTabs = pane.editorTabIds.length > 0
  const slot = replaces && replaces !== tabId ? pane.editorTabIds.indexOf(replaces) : -1
  insertTabId(pane, tabId, slot)
  if (slot >= 0) pane.editorTabIds = pane.editorTabIds.filter((id) => id !== replaces)
  pane.activeEditorTabId = tabId
  if (!hadEditorTabs) pane.editorOpen = true
  pane.chatSelected = false
  if (preview) markPreview(state, pane, tabId)
  syncSoleEditorTabCloseability(state, paneId)
  return true
}

function releaseEditorTabModel(get: PaneGet, paneId: string, tabId: string): void {
  const buf = get().buffers?.find((b) => b.id === tabId)
  if (!buf) return
  if (!isEditorContent(buf) || !buf.path) return
  getEditorHost()?.manager.closeBuffer(paneId, documentUri(documentRefOf(buf)))
}

function activateEditorTab(state: WindowPaneState, paneId: string, tabId: string): void {
  const pane = state.panes[paneId]
  if (!pane || !pane.editorTabIds.includes(tabId)) return
  pane.activeEditorTabId = tabId
  pane.chatSelected = false
  state.activePaneId = paneId
  touchPane(state, paneId)
}

function activateChat(state: WindowPaneState, paneId: string): void {
  const pane = state.panes[paneId]
  if (!pane || !pane.chatId) return
  pane.chatSelected = true
  state.activePaneId = paneId
  touchPane(state, paneId)
}

function removeEditorTab(state: WindowPaneState, paneId: string, tabId: string): void {
  const pane = state.panes[paneId]
  if (!pane) return
  const closedIndex = pane.editorTabIds.indexOf(tabId)
  const wasActive = pane.activeEditorTabId === tabId
  pane.editorTabIds = pane.editorTabIds.filter((id) => id !== tabId)
  if (wasActive) {
    const lastIndex = pane.editorTabIds.length - 1
    pane.activeEditorTabId = pane.editorTabIds[closedIndex] ?? pane.editorTabIds[lastIndex] ?? null
  }
  if (pane.editorTabIds.length === 0) pane.editorOpen = false
  syncSoleEditorTabCloseability(state, paneId)
  if (isPaneEmpty(pane) && paneCanSafelyLoseLastTab(state, paneId)) removePane(state, paneId)
}

function removeEditorTabFromPane(set: PaneSet, get: PaneGet, paneId: string, tabId: string): void {
  if (get().panes[paneId]?.editorTabIds.includes(tabId)) releaseEditorTabModel(get, paneId, tabId)
  set((state) => removeEditorTab(state, paneId, tabId))
}

function moveTabBetweenPanes(state: WindowPaneState, move: TabMove): void {
  const { tabId, fromPaneId, toPaneId } = move
  const fromPane = state.panes[fromPaneId]
  const toPane = state.panes[toPaneId]
  if (!fromPane || !toPane) return
  fromPane.editorTabIds = fromPane.editorTabIds.filter((id) => id !== tabId)
  if (fromPane.activeEditorTabId === tabId) {
    fromPane.activeEditorTabId = fromPane.editorTabIds[0] ?? null
  }
  if (fromPane.editorTabIds.length === 0) fromPane.editorOpen = false

  if (!toPane.editorTabIds.includes(tabId)) toPane.editorTabIds.push(tabId)
  toPane.activeEditorTabId = tabId
  toPane.editorOpen = true

  focusPane(state, toPaneId)
  syncSoleEditorTabCloseability(state, fromPaneId)
  syncSoleEditorTabCloseability(state, toPaneId)
}

function moveEditorTabToPane(set: PaneSet, get: PaneGet, move: TabMove): void {
  const { tabId, fromPaneId } = move
  set((state) => moveTabBetweenPanes(state, move))
  if (get().panes[fromPaneId]?.editorTabIds.includes(tabId)) return
  releaseEditorTabModel(get, fromPaneId, tabId)
}

function swapTab(pane: PaneGroup, fromId: string, toId: string): boolean {
  const index = pane.editorTabIds.indexOf(fromId)
  if (index === -1) return false
  pane.editorTabIds = pane.editorTabIds.includes(toId)
    ? pane.editorTabIds.filter((_, i) => i !== index)
    : pane.editorTabIds.map((id, i) => (i === index ? toId : id))
  if (pane.activeEditorTabId === fromId) pane.activeEditorTabId = toId
  return true
}

function swapTabEverywhere(state: WindowPaneState, fromId: string, toId: string): void {
  for (const pane of Object.values(state.panes)) {
    if (swapTab(pane, fromId, toId)) syncSoleEditorTabCloseability(state, pane.id)
  }
}

function replaceEditorTab(set: PaneSet, get: PaneGet, fromId: string, toId: string): void {
  for (const pane of Object.values(get().panes)) {
    if (pane.editorTabIds.includes(fromId)) releaseEditorTabModel(get, pane.id, fromId)
  }
  set((state) => swapTabEverywhere(state, fromId, toId))
}

function setEditorTabPreview(state: WindowPaneState, paneId: string, tabId: string): void {
  const pane = state.panes[paneId]
  if (!pane || !pane.editorTabIds.includes(tabId)) return
  if (!Array.isArray(state.buffers)) return
  const bufferById = new Map(state.buffers.map((b) => [b.id, b]))
  for (const id of pane.editorTabIds) {
    const buf = bufferById.get(id)
    if (buf) buf.isPreview = id === tabId
  }
}

function paneTabBuffer(
  state: WindowPaneState,
  paneId: string,
  tabId: string,
): PaneContent | undefined {
  const pane = state.panes[paneId]
  if (!pane || !pane.editorTabIds.includes(tabId)) return undefined
  if (!Array.isArray(state.buffers)) return undefined
  return state.buffers.find((b) => b.id === tabId)
}

function pinEditorTab(state: WindowPaneState, paneId: string, tabId: string): void {
  const buf = paneTabBuffer(state, paneId, tabId)
  if (buf) buf.isPinned = true
}

function unpinEditorTab(state: WindowPaneState, paneId: string, tabId: string): void {
  const buf = paneTabBuffer(state, paneId, tabId)
  if (buf) buf.isPinned = false
}

function lockPane(state: WindowPaneState, paneId: string): void {
  const pane = state.panes[paneId]
  if (pane) pane.locked = true
}

function unlockPane(state: WindowPaneState, paneId: string): void {
  const pane = state.panes[paneId]
  if (pane) pane.locked = false
}

function reorderEditorTabs(
  state: WindowPaneState,
  paneId: string,
  tabId: string,
  targetIndex: number,
): void {
  const pane = state.panes[paneId]
  if (!pane) return
  const ids = [...pane.editorTabIds]
  const startIndex = ids.indexOf(tabId)
  if (startIndex === -1) return
  const [moved] = ids.splice(startIndex, 1)
  const clampedTarget = Math.max(0, Math.min(targetIndex, ids.length))
  ids.splice(clampedTarget, 0, moved)
  pane.editorTabIds = ids
}

function clearEditorTabPreviewEverywhere(state: WindowPaneState): void {
  if (!Array.isArray(state.buffers)) return
  for (const buf of state.buffers) buf.isPreview = false
}

function stepEditorTab(
  get: PaneGet,
  paneId: string,
  step: typeof NEXT_TAB | typeof PREVIOUS_TAB,
): void {
  const pane = get().panes[paneId]
  if (!pane || pane.editorTabIds.length <= 1) return
  const count = pane.editorTabIds.length
  const unset = step === NEXT_TAB ? -1 : 0
  const curr = pane.activeEditorTabId ? pane.editorTabIds.indexOf(pane.activeEditorTabId) : unset
  const next = pane.editorTabIds[(curr + step + count) % count]
  get().paneActions.activateEditorTabInPane(pane.id, next)
}

export function createEditorTabActions(set: PaneSet, get: PaneGet): EditorTabActions {
  return {
    activateEditorTabInPane: (paneId, tabId) =>
      set((state) => activateEditorTab(state, paneId, tabId)),
    activateChatInPane: (paneId) => set((state) => activateChat(state, paneId)),
    addEditorTabToPane: (paneId, tab) => set((state) => void placeTab(state, paneId, tab.id)),
    removeEditorTabFromPane: (paneId, tabId) => removeEditorTabFromPane(set, get, paneId, tabId),
    moveEditorTabToPane: (tabId, fromPaneId, toPaneId) =>
      moveEditorTabToPane(set, get, { tabId, fromPaneId, toPaneId }),
    replaceEditorTab: (fromId, toId) => replaceEditorTab(set, get, fromId, toId),
    setEditorTabPreview: (paneId, tabId) =>
      set((state) => setEditorTabPreview(state, paneId, tabId)),
    pinEditorTab: (paneId, tabId) => set((state) => pinEditorTab(state, paneId, tabId)),
    unpinEditorTab: (paneId, tabId) => set((state) => unpinEditorTab(state, paneId, tabId)),
    lockPane: (paneId) => set((state) => lockPane(state, paneId)),
    unlockPane: (paneId) => set((state) => unlockPane(state, paneId)),
    reorderEditorTabs: (paneId, tabId, targetIndex) =>
      set((state) => reorderEditorTabs(state, paneId, tabId, targetIndex)),
    clearEditorTabPreviewEverywhere: () => set(clearEditorTabPreviewEverywhere),
    switchToNextEditorTab: (paneId) => stepEditorTab(get, paneId, NEXT_TAB),
    switchToPreviousEditorTab: (paneId) => stepEditorTab(get, paneId, PREVIOUS_TAB),
  }
}
