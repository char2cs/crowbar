import type { RpcFailure } from './rpc-failure'

const NEEDS_APPROVAL = 'needs-approval'

export class PaneRequestError extends Error {
  readonly code: string
  readonly needsApproval: boolean

  constructor(failure: RpcFailure) {
    super(failure.message)
    this.name = 'PaneRequestError'
    this.code = failure.code
    this.needsApproval = failure.code === NEEDS_APPROVAL
  }
}
