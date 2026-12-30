import type { FlowName } from './flow-name.js'
import type { NewThreadRequest } from './new-thread-request.js'

export type HostCall =
  | { kind: 'shell.openFile'; path: string }
  | { kind: 'shell.openRow'; folderId: string }
  | { kind: 'shell.openThread'; threadId: string }
  | ({ kind: 'shell.newThread'; flow?: FlowName } & Omit<NewThreadRequest, 'flow'>)
  | { kind: 'shell.openSettings' }
  | { kind: 'shell.openExternal'; url: string }
