import type { WindowPaneState } from '../../stores/window-pane-state'

export interface PaneGet {
  (): WindowPaneState
}
