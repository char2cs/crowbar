import type { DraftTarget } from '@/entries/document/draft-target'
import type { EditorTabBase } from '../editor/editor-tab-base'
import type { PaneGroup } from './pane-group'
import type { SplitDirection } from '../split-direction'
import type { SplitPlacement } from '../split-placement'
import type { PaneDropZone } from '../pane-drop-zone'
import type { ChatPlacement } from '../chat-placement'

interface OpenChatOptions {
  projectId?: string
  workspaceId?: string | null
  runnerId?: string | null
}

export interface PaneActions {
  splitPane(
    paneId: string,
    direction: SplitDirection,
    bufferId?: string,
    placement?: SplitPlacement,
  ): string | null
  openChat(chatId: string, opts?: OpenChatOptions): void
  dropChatOnPane(
    chatId: string,
    paneId: string,
    zone: NonNullable<PaneDropZone>,
    workspaceId?: string | null,
  ): void
  detachPane(paneId: string): void
  closePane(paneId: string): void
  closeView(viewId: string): void
  reorderView(viewId: string, targetId: string, mode: 'before' | 'after'): void
  pinView(viewId: string): void
  unpinView(viewId: string): void
  forgetChat(chatId: string): void
  retargetPane(
    paneId: string,
    chatId: string,
    runnerId: string | null,
    placement?: ChatPlacement,
  ): void
  setPaneRunner(paneId: string, runnerId: string | null): void
  holdDraftTarget(chatId: string, target: DraftTarget): void
  placeRestoredMembers(placed: ReadonlyMap<string, string>, gone: ReadonlySet<string>): void
  adoptBackgroundChat(chatId: string, projectId: string, workspaceId?: string | null): void
  activateView(viewId: string): void
  setActivePane(paneId: string): void
  activateEditorTabInPane(paneId: string, tabId: string): void
  activateChatInPane(paneId: string): void
  addEditorTabToPane(paneId: string, tab: EditorTabBase): void
  removeEditorTabFromPane(paneId: string, tabId: string): void
  moveEditorTabToPane(tabId: string, fromPaneId: string, toPaneId: string): void
  replaceEditorTab(fromId: string, toId: string): void
  setEditorTabPreview(paneId: string, tabId: string): void
  pinEditorTab(paneId: string, tabId: string): void
  unpinEditorTab(paneId: string, tabId: string): void
  lockPane(paneId: string): void
  unlockPane(paneId: string): void
  reorderEditorTabs(paneId: string, tabId: string, targetIndex: number): void
  resizePaneSplit(splitId: string, sizes: [number, number]): void
  distributePaneSplit(splitId: string): void
  togglePaneFullscreen(paneId: string): void
  exitPaneFullscreen(): void
  getAllPaneGroups(): PaneGroup[]
  getPaneById(paneId: string): PaneGroup | null
  getPaneByEditorTabId(tabId: string): PaneGroup | null
  getActivePane(): PaneGroup | null
  clearEditorTabPreviewEverywhere(): void
  switchToNextEditorTab(paneId: string): void
  switchToPreviousEditorTab(paneId: string): void
  navigateToPane(direction: 'left' | 'right' | 'up' | 'down'): void
  setActiveProject(projectId: string): void
  closeViewsForProject(projectId: string): void
}
