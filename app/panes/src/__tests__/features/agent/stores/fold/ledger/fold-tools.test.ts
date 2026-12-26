import { describe, expect, it } from 'vitest'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const WHY = 'Allow Git to update its read-only metadata so I can commit?'

type ToolRow = { name: string; kind: string; target?: string }
type AskRow = { toolName: string; toolTarget?: string; detail?: string }

function gated(tool: ToolRow | null, ask: AskRow) {
  const l = ledger()
  const call = tool && {
    ...tool,
    toolId: 'c1',
    phase: 'pre' as const,
  }
  const rows = [
    l.start('turn-1'),
    ...(call ? [l.row('tool_call', call, { turnId: 'turn-1' })] : []),
    l.row(
      'ask',
      {
        askId: 'q1',
        event: 'permission',
        toolId: tool ? 'c1' : undefined,
        answerable: true,
        ...ask,
      },
      { turnId: 'turn-1' },
    ),
  ]
  return applyRows(emptyFeed(), rows).items.get('a:q1') as AskItem
}

describe('applyAsk', () => {
  it.each<[string, ToolRow | null, AskRow, Partial<AskItem>]>([
    [
      'knows the kind of call an ask gates, from that call’s own row',
      { name: 'commandExecution', kind: 'execute' },
      { toolName: 'commandExecution' },
      { family: 'execute' },
    ],
    [
      'names the file an ask gates as the gated call’s row names it',
      { name: 'Edit', kind: 'edit', target: 'src/a.go' },
      { toolName: 'Edit', toolTarget: '/ws/repo/src/a.go' },
      { toolTarget: 'src/a.go' },
    ],
    [
      'keeps the agent’s own sentence on why it asks',
      null,
      { toolName: 'commandExecution', detail: WHY },
      { detail: WHY },
    ],
  ])('%s', (_name, tool, ask, expected) => {
    expect(gated(tool, ask)).toMatchObject(expected)
  })
})
