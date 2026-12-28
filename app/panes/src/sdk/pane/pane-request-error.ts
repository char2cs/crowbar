import type { RpcFailure } from '../payload/rpc/rpc-failure.js'

const NEEDS_APPROVAL = 'NeedsApproval'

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
