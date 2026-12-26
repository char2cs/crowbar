import { useEffect, useMemo } from 'react'
import { useStore } from 'zustand'
import { useThreadTabs } from '@/features/extension-page/use-thread-tabs'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { hasUnsavedEdits, type PaneContent } from '@/features/panes/types/content/pane-content'
import { usePaneNewTabActions } from '@/features/tabs/hooks/tab/use-pane-new-tab-actions'
import { useBuffersByIds } from '@/features/workspace/stores/hooks/use-buffer-store'
import {
  onNativeChromeIntent,
  setNativeTabs,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeTabs } from '@/features/window/native-chrome/screen/native-tabs'

type NativeTab = NativeTabs['tabs'][number]

const TERMINAL = 'terminal'
const NEW_TAB = 'newTab'
const TERMINAL_ACTION = { id: TERMINAL, title: 'New Terminal', icon: 'TerminalWindow' }
const REVIEW_ICON = 'git-pull-request'

interface NewTabHandlers {
  onNewTerminal: () => void
  onOpenPage: (actionId: string) => void
}

function kindOf(buffer: PaneContent): Pick<NativeTab, 'kind' | 'path'> {
  switch (buffer.type) {
    case TERMINAL:
      return { kind: TERMINAL, path: null }
    case 'browser':
      return { kind: 'browser', path: null }
    case 'newTabPage':
      return { kind: NEW_TAB, path: null }
    case 'markdownPreview':
    case 'htmlPreview':
      return { kind: 'preview', path: buffer.source.path }
    case 'extensionPage':
      return { kind: buffer.icon === REVIEW_ICON ? 'review' : 'file', path: null }
    default:
      return { kind: 'file', path: buffer.path ?? null }
  }
}

function closeTab(paneId: string, bufferId: string) {
  const { buffers, paneActions, bufferActions } = windowPaneStore.getState()
  if (buffers.find((b) => b.id === bufferId)?.isUncloseable) return
  paneActions.removeEditorTabFromPane(paneId, bufferId)
  bufferActions.closeBuffer(bufferId)
}

function snapshotOf(
  buffers: readonly PaneContent[],
  activeId: string | null,
  newTabActions: NativeTabs['newTabActions'],
): NativeTabs {
  const tabs = buffers.map((buffer) => ({
    id: buffer.id,
    title: buffer.name,
    ...kindOf(buffer),
    active: buffer.id === activeId,
    dirty: hasUnsavedEdits(buffer),
    closable: !buffer.isUncloseable,
  }))
  return { tabs, newTabActions }
}

function runNewTabAction(actionId: string, handlers: NewTabHandlers): void {
  if (actionId === TERMINAL) return handlers.onNewTerminal()
  handlers.onOpenPage(actionId)
}

function handleIntent(intent: NativeChromeIntent, paneId: string, handlers: NewTabHandlers): void {
  switch (intent.type) {
    case 'selectTab':
      windowPaneStore.getState().paneActions.activateEditorTabInPane(paneId, intent.id)
      return
    case 'closeTab':
      closeTab(paneId, intent.id)
      return
    case NEW_TAB:
      runNewTabAction(intent.actionId, handlers)
  }
}

export function useNativeTabs(paneId: string, wsId: string) {
  const tabIds = useStore(windowPaneStore, (s) => s.panes[paneId]?.editorTabIds)
  const activeId = useStore(windowPaneStore, (s) => s.panes[paneId]?.activeEditorTabId ?? null)
  const buffers = useBuffersByIds(tabIds ?? [])
  const { onNewTerminal } = usePaneNewTabActions(wsId, paneId)
  const { offered, onOpenPage } = useThreadTabs(paneId, wsId)

  const snapshot = useMemo<NativeTabs>(
    () => snapshotOf(buffers, activeId, [TERMINAL_ACTION, ...offered]),
    [buffers, activeId, offered],
  )
  useEffect(() => {
    setNativeTabs(snapshot)
  }, [snapshot])
  useEffect(
    () => () => {
      setNativeTabs({ tabs: [], newTabActions: [] })
    },
    [],
  )

  useEffect(
    () =>
      onNativeChromeIntent((intent) => handleIntent(intent, paneId, { onNewTerminal, onOpenPage })),
    [paneId, onNewTerminal, onOpenPage],
  )
}
