import { describe, expect, it } from 'vitest'
import type { RowKind } from '@/features/agent/api/row/row-kind'
import ledgerKinds from '@/__tests__/__fixtures__/transcript/ledger-kinds.json'

const rowKinds: Record<RowKind, true> = {
  user_message: true,
  turn_started: true,
  prompt_queued: true,
  prompt_settled: true,
  queue: true,
  turn_ended: true,
  turn_failed: true,
  session_bound: true,
  session_lost: true,
  marker: true,
  runner_started: true,
  runner_exited: true,
  assistant_text: true,
  reasoning: true,
  tool_call: true,
  ask: true,
  ask_resolved: true,
  subagent: true,
  plan: true,
  move: true,
  shell: true,
}

describe('LedgerRow', () => {
  it('names exactly the row kinds the daemon accepts', () => {
    expect(Object.keys(rowKinds).sort()).toEqual(ledgerKinds.rowKinds)
  })
})
