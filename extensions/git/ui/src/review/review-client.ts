import type { PaneClient } from '@crowbar/pane-sdk'

export type ReviewClient = Pick<PaneClient, 'onLifecycle' | 'onTheme' | 'setState'>
