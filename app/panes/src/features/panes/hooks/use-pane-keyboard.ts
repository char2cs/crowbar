import { useEffect } from 'react'
import { ensurePaneChatThenOpen, openNewTabPage } from '../lib/pane-command-actions'
import { getPaneScopeForPaneId } from '../utils/pane-routing'
import { useWorkspaceStore } from '@/features/workspace/stores/workspace-context'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { showingLayout } from '@/features/panes/lib/view-state'
import { useEffectiveChordMap } from '@/features/keymaps/hooks/use-effective-keymap'
import { eventMatchesChord } from '@/features/keymaps/utils/chord'
import { createChat } from '@/features/agent/api/agent-chat-creates'
import {
  createSurfaceFor,
  defaultProvider,
  providerCanStartOnTerminal,
} from '@/features/agent/api/agent-providers-api'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { toastSpawnFailure } from '@/features/agent/lib/spawn-error'
import { presetChatLandingPresentation } from '@/features/agent/hooks/use-chat-presentation'
import {
  openDocumentFromDialog,
  openUntitledDocument,
} from '@/features/editor/documents/open-document'
import { isTauri } from '@/lib/crowbar-bridge'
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
} from '@/features/keymaps/registry'

function focusedEditorPaneId(): string | null {
  const view = document.activeElement?.closest('[data-editor-view]')
  return view?.closest('[data-pane-id]')?.getAttribute('data-pane-id') ?? null
}

export function usePaneKeyboard() {
  const workspaceStore = useWorkspaceStore()
  const chordMap = useEffectiveChordMap()

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.defaultPrevented) return
      const matches = (commandId: string): boolean => {
        const chord = chordMap[commandId]
        return chord ? eventMatchesChord(e, chord) : false
      }

      const editorPaneId = matches(AGENT_NEW_CHAT) ? focusedEditorPaneId() : null
      if (matches(TAB_NEW) || editorPaneId) {
        e.preventDefault()
        openNewTabPage(
          workspaceStore.getState().workspaceId,
          editorPaneId ?? windowPaneStore.getState().activePaneId,
        )
        return
      }

      if (matches(TAB_NEW_TERMINAL)) {
        e.preventDefault()
        const targetPaneId = windowPaneStore.getState().activePaneId
        ensurePaneChatThenOpen(
          workspaceStore.getState().workspaceId,
          targetPaneId,
          (paneId, wsId) => {
            windowPaneStore
              .getState()
              .bufferActions.openContent({ type: 'terminal', workspaceId: wsId }, { paneId })
          },
        )
        return
      }

      if (matches(TAB_NEW_FILE)) {
        e.preventDefault()
        const targetPaneId = windowPaneStore.getState().activePaneId
        ensurePaneChatThenOpen(
          workspaceStore.getState().workspaceId,
          targetPaneId,
          (paneId, wsId) => void openUntitledDocument(wsId, paneId),
        )
        return
      }

      if (matches(TAB_OPEN_FILE) && isTauri()) {
        e.preventDefault()
        void openDocumentFromDialog(windowPaneStore.getState().activePaneId)
        return
      }

      if (matches(AGENT_NEW_CHAT) || matches(AGENT_NEW_CHAT_TERMINAL)) {
        const wantsTerminal = matches(AGENT_NEW_CHAT_TERMINAL)
        e.preventDefault()
        const state = workspaceStore.getState()
        const provider = defaultProvider(useAgentProvidersStore.getState().providers)
        if (!provider) return
        const surface = createSurfaceFor(
          provider,
          wantsTerminal && providerCanStartOnTerminal(provider) ? 'terminal' : undefined,
        )
        createChat({
          id: crypto.randomUUID(),
          opId: crypto.randomUUID(),
          wsId: state.workspaceId,
          provider: provider.id,
          surface,
        })
          .then((chatId) => {
            if (surface === 'terminal') {
              presetChatLandingPresentation(chatId, 'terminal')
            }
            windowPaneStore
              .getState()
              .paneActions.openChat(chatId, { workspaceId: state.workspaceId })
          })
          .catch((err: unknown) => toastSpawnFailure(err, provider.displayName, 'start'))
        return
      }

      if (matches(TAB_REOPEN_CLOSED)) {
        e.preventDefault()
        windowPaneStore.getState().bufferActions.reopenLastClosedBuffer()
        return
      }

      if (matches(TAB_CLOSE)) {
        e.preventDefault()
        const state = windowPaneStore.getState()
        const paneId = state.activePaneId
        const pane = state.panes[paneId]
        if (!pane) return
        if (pane.editorTabIds.length === 0) {
          const scope = getPaneScopeForPaneId(
            showingLayout(state),
            state.bottomLayout,
            state.panes,
            paneId,
          )
          if (scope.length > 1) {
            state.paneActions.closePane(paneId)
          }
          return
        }
        const tabId = pane.activeEditorTabId
        if (!tabId) return
        const buf = state.buffers.find((b) => b.id === tabId)
        if (buf && buf.type === 'editor' && buf.isDirty) {
          state.bufferActions.setPendingClose({ bufferId: tabId, paneId })
          return
        }
        state.paneActions.removeEditorTabFromPane(paneId, tabId)
        state.bufferActions.closeBuffer(tabId)
        return
      }

      const navTargets: Array<[string, 'left' | 'right' | 'up' | 'down']> = [
        [PANE_NAVIGATE_LEFT, 'left'],
        [PANE_NAVIGATE_RIGHT, 'right'],
        [PANE_NAVIGATE_UP, 'up'],
        [PANE_NAVIGATE_DOWN, 'down'],
      ]
      for (const [commandId, direction] of navTargets) {
        if (matches(commandId)) {
          e.preventDefault()
          windowPaneStore.getState().paneActions.navigateToPane(direction)
          return
        }
      }
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [workspaceStore, chordMap])
}
