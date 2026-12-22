import type { PaneParams } from './pane-params.js'

type LifecycleEvent = 'mount' | 'activate' | 'deactivate' | 'park' | 'destroy'

export interface LifecycleMessage {
  paneId: string
  event: LifecycleEvent
  params: PaneParams
  state: unknown
}
