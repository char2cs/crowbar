import type { WindowPaneState } from '../../stores/window-pane-state'

interface PaneRecipe {
  (state: WindowPaneState): void
}

export interface PaneSet {
  (recipe: PaneRecipe): void
}
