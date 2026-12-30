import type { FlowName } from './flow-name.js'

export type HostCall =
  | { kind: 'shell.openFile'; path: string }
  | { kind: 'shell.openRow'; folderId: string }
  | { kind: 'shell.openThread'; threadId: string }
  | { kind: 'shell.newThread'; folderId?: string; flow?: FlowName; text?: string }
  | { kind: 'shell.openSettings' }
  | { kind: 'shell.openExternal'; url: string }
