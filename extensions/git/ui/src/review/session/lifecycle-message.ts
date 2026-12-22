import type { PaneClient } from '@crowbar/pane-sdk'

type LifecycleListener = Parameters<PaneClient['onLifecycle']>[0]

export type LifecycleMessage = Parameters<LifecycleListener>[0]
