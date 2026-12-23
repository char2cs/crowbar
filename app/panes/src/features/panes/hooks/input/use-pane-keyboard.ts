import { useEffect } from 'react'
import {
  ensurePaneChatThenOpen,
  openNewTabPage,
} from '@/features/panes/lib/action/pane-command-actions'
import { getPaneScopeForPaneId } from '@/features/panes/lib/action/pane-routing'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { useWorkspaceStore } from '@/features/workspace/stores/registry/workspace-context'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { showingLayout } from '@/features/panes/lib/view/view-state'
import { useEffectiveChordMap } from '@/features/keymaps/use-effective-keymap'
import { eventMatchesChord } from '@/features/keymaps/lib/chord'
import { createChat } from '@/features/agent/api/chat/agent-chat-creates'
import {
  createSurfaceFor,
  defaultProvider,
  providerCanStartOnTerminal,
} from '@/features/agent/api/provider/agent-providers-api'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { toastSpawnFailure } from '@/features/agent/lib/chat/spawn-error'
import { presetChatLandingPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import {
  openDocumentFromDialog,
  openUntitledDocument,
} from '@/features/editor/documents/open/open-document'
import { isTauri } from '@/lib/native/tauri-runtime'
import {
  AGENT_NEW_CHAT,
  AGENT_NEW_CHAT_TERMINAL,
  PANE_NAVIGATE_DOWN,
  PANE_NAVIGATE_LEFT,
  PANE_NAVIGATE_RIGHT,
  PANE_NAVIGATE_UP,
  TAB_CLOSE,
  TAB_NEW,
  TAB_NEW_FILE,
  TAB_NEW_TERMINAL,
  TAB_OPEN_FILE,
  TAB_REOPEN_CLOSED,
} from '@/features/keymaps/lib/registry'

const TERMINAL = 'terminal'
const EDITOR = 'editor'
const NAVIGATE_COMMANDS = [
  [PANE_NAVIGATE_LEFT, 'left'],
  [PANE_NAVIGATE_RIGHT, 'right'],
  [PANE_NAVIGATE_UP, 'up'],
  [PANE_NAVIGATE_DOWN, 'down'],
] as const

type WorkspaceStore = ReturnType<typeof useWorkspaceStore>

interface KeyContext {
  e: KeyboardEvent
  matches: (commandId: string) => boolean
  workspaceStore: WorkspaceStore
}

function focusedEditorPaneId(): string | null {
  const view = document.activeElement?.closest('[data-editor-view]')
  return view?.closest('[data-pane-id]')?.getAttribute('data-pane-id') ?? null
}

function openNewTab(ctx: KeyContext): boolean {
  const editorPaneId = ctx.matches(AGENT_NEW_CHAT) ? focusedEditorPaneId() : null
  if (!ctx.matches(TAB_NEW) && !editorPaneId) return false
  ctx.e.preventDefault()
  openNewTabPage(
    ctx.workspaceStore.getState().workspaceId,
    editorPaneId ?? windowPaneStore.getState().activePaneId,
  )
  return true
}

function openTerminalTab(ctx: KeyContext): boolean {
  if (!ctx.matches(TAB_NEW_TERMINAL)) return false
  ctx.e.preventDefault()
  const targetPaneId = windowPaneStore.getState().activePaneId
  ensurePaneChatThenOpen(ctx.workspaceStore.getState().workspaceId, targetPaneId, (paneId, wsId) =>
    windowPaneStore
      .getState()
      .bufferActions.openContent({ type: TERMINAL, workspaceId: wsId }, { paneId }),
  )
  return true
}

function openUntitledFile(ctx: KeyContext): boolean {
  if (!ctx.matches(TAB_NEW_FILE)) return false
  ctx.e.preventDefault()
  const targetPaneId = windowPaneStore.getState().activePaneId
  ensurePaneChatThenOpen(
    ctx.workspaceStore.getState().workspaceId,
    targetPaneId,
    (paneId, wsId) => void openUntitledDocument(wsId, paneId),
  )
  return true
}

function openFileDialog(ctx: KeyContext): boolean {
  if (!ctx.matches(TAB_OPEN_FILE) || !isTauri()) return false
  ctx.e.preventDefault()
  void openDocumentFromDialog(windowPaneStore.getState().activePaneId)
  return true
}

function openStartedChat(chatId: string, surface: string | undefined, workspaceId: string): void {
  if (surface === TERMINAL) presetChatLandingPresentation(chatId, TERMINAL)
  windowPaneStore.getState().paneActions.openChat(chatId, { workspaceId })
}

function startNewChat(ctx: KeyContext): boolean {
  const wantsTerminal = ctx.matches(AGENT_NEW_CHAT_TERMINAL)
  if (!ctx.matches(AGENT_NEW_CHAT) && !wantsTerminal) return false
  ctx.e.preventDefault()
  const { workspaceId } = ctx.workspaceStore.getState()
  const provider = defaultProvider(useAgentProvidersStore.getState().providers)
  if (!provider) return true
  const onTerminal = wantsTerminal && providerCanStartOnTerminal(provider)
  const surface = createSurfaceFor(provider, onTerminal ? TERMINAL : undefined)
  const started = createChat({
    id: crypto.randomUUID(),
    opId: crypto.randomUUID(),
    wsId: workspaceId,
    provider: provider.id,
    surface,
  })
  started
    .then((chatId) => openStartedChat(chatId, surface, workspaceId))
    .catch((err: unknown) => toastSpawnFailure(err, provider.displayName, 'start'))
  return true
}

function reopenClosedTab(ctx: KeyContext): boolean {
  if (!ctx.matches(TAB_REOPEN_CLOSED)) return false
  ctx.e.preventDefault()
  windowPaneStore.getState().bufferActions.reopenLastClosedBuffer()
  return true
}

function closeEmptyPane(state: WindowPaneState, paneId: string): void {
  const scope = getPaneScopeForPaneId(showingLayout(state), state.bottomLayout, state.panes, paneId)
  if (scope.length > 1) state.paneActions.closePane(paneId)
}

function closeActiveEditorTab(state: WindowPaneState, paneId: string, tabId: string): void {
  const buf = state.buffers.find((b) => b.id === tabId)
  if (buf?.type === EDITOR && buf.isDirty) {
    state.bufferActions.setPendingClose({ bufferId: tabId, paneId })
    return
  }
  state.paneActions.removeEditorTabFromPane(paneId, tabId)
  state.bufferActions.closeBuffer(tabId)
}

function closeTab(ctx: KeyContext): boolean {
  if (!ctx.matches(TAB_CLOSE)) return false
  ctx.e.preventDefault()
  const state = windowPaneStore.getState()
  const paneId = state.activePaneId
  const pane = state.panes[paneId]
  if (!pane) return true
  if (pane.editorTabIds.length === 0) {
    closeEmptyPane(state, paneId)
    return true
  }
  if (pane.activeEditorTabId) closeActiveEditorTab(state, paneId, pane.activeEditorTabId)
  return true
}

function navigatePane(ctx: KeyContext): boolean {
  const target = NAVIGATE_COMMANDS.find(([commandId]) => ctx.matches(commandId))
  if (!target) return false
  ctx.e.preventDefault()
  windowPaneStore.getState().paneActions.navigateToPane(target[1])
  return true
}

const KEY_HANDLERS = [
  openNewTab,
  openTerminalTab,
  openUntitledFile,
  openFileDialog,
  startNewChat,
  reopenClosedTab,
  closeTab,
  navigatePane,
]

function dispatchPaneKey(
  e: KeyboardEvent,
  chordMap: Record<string, string>,
  workspaceStore: WorkspaceStore,
): void {
  if (e.defaultPrevented) return
  const matches = (commandId: string): boolean => {
    const chord = chordMap[commandId]
    return chord ? eventMatchesChord(e, chord) : false
  }
  const ctx: KeyContext = { e, matches, workspaceStore }
  KEY_HANDLERS.some((handle) => handle(ctx))
}

export function usePaneKeyboard() {
  const workspaceStore = useWorkspaceStore()
  const chordMap = useEffectiveChordMap()

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => dispatchPaneKey(e, chordMap, workspaceStore)
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [workspaceStore, chordMap])
}
