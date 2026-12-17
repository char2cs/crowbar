import type { StateCreator } from 'zustand'
import type { WindowPaneState } from '../window-pane-state'
import type { PaneActions } from '@/features/panes/types/pane-actions'
import type { PaneGet } from '@/features/panes/types/pane-get'
import type { PaneSet } from '@/features/panes/types/pane-set'
import type { PaneContent } from '@/features/panes/types/pane-content'
import type { ViewState } from '@/features/panes/types/view-state'
import { initialViewState } from '@/features/panes/lib/view-state'
import { disposeBuffers, releaseUnreferencedBuffers } from '@/features/panes/lib/buffer-release'
import { commitViewWrite } from '@/features/panes/lib/view-ops'
import { createViewActions } from './pane-actions/view-actions'
import { createChatDropActions } from './pane-actions/chat-drop-actions'
import { createRunnerActions } from './pane-actions/runner-actions'
import { createLayoutActions } from './pane-actions/layout-actions'
import { createEditorTabActions } from './pane-actions/editor-tab-actions'

export interface PaneSlice extends ViewState {
  paneActions: PaneActions
}

type RawSet = Parameters<
  StateCreator<WindowPaneState, [['zustand/immer', never]], [], PaneSlice>
>[0]

function commit(rawSet: RawSet, recipe: Parameters<PaneSet>[0]): void {
  let released: PaneContent[] = []
  rawSet((state) => {
    commitViewWrite(state, recipe)
    released = releaseUnreferencedBuffers(state)
  })
  disposeBuffers(released)
}

function createPaneActions(set: PaneSet, get: PaneGet): PaneActions {
  return {
    ...createViewActions(set, get),
    ...createChatDropActions(set),
    ...createRunnerActions(set),
    ...createLayoutActions(set, get),
    ...createEditorTabActions(set, get),
  }
}

export const createPaneSlice: StateCreator<
  WindowPaneState,
  [['zustand/immer', never]],
  [],
  PaneSlice
> = (rawSet, get) => {
  const set: PaneSet = (recipe) => commit(rawSet, recipe)
  return {
    ...initialViewState(),
    activeProjectId: null,
    paneActions: createPaneActions(set, get),
  }
}
