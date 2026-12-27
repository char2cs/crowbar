import type { RpcFailure } from './rpc-failure.js'

export interface RpcAnswer {
  id: number
  result?: unknown
  error?: RpcFailure
}
