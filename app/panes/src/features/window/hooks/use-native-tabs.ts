import { useEffect, useMemo } from 'react'
import { useStore } from 'zustand'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { hasUnsavedEdits, type PaneContent } from '@/features/panes/types/pane-content'
import { usePaneNewTabActions } from '@/features/tabs/hooks/use-pane-new-tab-actions'
import { usePaneCanReviewBranch } from '@/features/panes/hooks/use-pane-can-review-branch'
import { useBuffersByIds } from '@/features/workspace/stores/hooks/use-buffer-store'
import {
  onNativeChromeIntent,
  setNativeTabs,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/native-chrome-intent'
import type { NativeTabs } from '@/features/window/native-chrome/types/native-tabs'

type NativeTab = NativeTabs['tabs'][number]

const TERMINAL = 'terminal'
const REVIEW = 'review'
const NEW_TAB = 'newTab'
const TERMINAL_ACTION = { id: TERMINAL, title: 'New Terminal', icon: 'TerminalWindow' }
const REVIEW_ACTION = { id: REVIEW, title: 'Review Branch', icon: 'GitPullRequest' }
const ACTIONS_WITH_REVIEW = [TERMINAL_ACTION, REVIEW_ACTION]
const ACTIONS_WITHOUT_REVIEW = [TERMINAL_ACTION]

interface NewTabHandlers {
  canReview: boolean
  onNewTerminal: () => void
  onReviewBranch: () => void
}

function kindOf(buffer: PaneContent): Pick<NativeTab, 'kind' | 'path'> {
  switch (buffer.type) {
    case TERMINAL:
      return { kind: TERMINAL, path: null }
    case 'branchReview':
      return { kind: REVIEW, path: null }
    case 'browser':
      return { kind: 'browser', path: null }
    case 'newTabPage':
      return { kind: NEW_TAB, path: null }
    case 'markdownPreview':
    case 'htmlPreview':
      return { kind: 'preview', path: buffer.source.path }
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
  if (actionId === TERMINAL) handlers.onNewTerminal()
  if (actionId === REVIEW && handlers.canReview) handlers.onReviewBranch()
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
  const { onNewTerminal, onReviewBranch } = usePaneNewTabActions(wsId, paneId)
  const canReview = usePaneCanReviewBranch(paneId, wsId)

  const snapshot = useMemo<NativeTabs>(
    () => snapshotOf(buffers, activeId, canReview ? ACTIONS_WITH_REVIEW : ACTIONS_WITHOUT_REVIEW),
    [buffers, activeId, canReview],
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
      onNativeChromeIntent((intent) =>
        handleIntent(intent, paneId, { canReview, onNewTerminal, onReviewBranch }),
      ),
    [paneId, onNewTerminal, onReviewBranch, canReview],
  )
}
