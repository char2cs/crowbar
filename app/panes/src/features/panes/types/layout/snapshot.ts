import type { PaneContent } from '../content/pane-content'
import type { PersistablePane } from './persistable-pane'

export interface Snapshot<P extends PersistablePane = PersistablePane> {
  buffers: PaneContent[]
  panes: Record<string, P>
}
