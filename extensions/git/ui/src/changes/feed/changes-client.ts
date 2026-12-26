import type { PaneClient } from '@crowbar/pane-sdk'

export type ChangesClient = Pick<PaneClient, 'onTheme' | 'onSettings'>
