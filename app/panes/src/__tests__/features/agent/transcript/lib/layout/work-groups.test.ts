import { describe, expect, it } from 'vitest'
import type { ToolCallBody } from '@/features/agent/api/row/tool-call-body'
import { ItemMap } from '@/features/agent/stores/item/item-map'
import type { ReasoningItem } from '@/features/agent/stores/item/dialogue/reasoning-item'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { toolFamily } from '@/features/agent/transcript/lib/tool-family'
import {
  workAhead,
  workedSeconds,
  workRows,
} from '@/features/agent/transcript/lib/layout/work-groups'

let n = 0
function tool(
  body: Partial<ToolCallBody>,
  status: ToolItem['status'] = 'ok',
  turnId = 'turn-1',
): ToolItem {
  n += 1
  const full = { toolId: `tool-${n}`, phase: 'post' as const, ...body }
  return {
    kind: 'tool',
    id: `t:tool-${n}`,
    seq: n,
    turnId,
    at: '',
    toolId: full.toolId,
    scope: '',
    body: full,
    status,
    family: toolFamily(full),
  }
}

const text = (id: string): TranscriptItem => ({
  kind: 'text',
  id,
  seq: 0,
  turnId: 'turn-1',
  at: '',
  messageId: id,
  chunks: {},
  text: 'hi',
  settled: true,
  phase: '',
})

function reasoning(turnId: string, startedAt = '', endedAt = ''): ReasoningItem {
  n += 1
  const id = `r:${n}`
  return { kind: 'reasoning', id, seq: n, turnId, at: endedAt, text: 'hm', startedAt, endedAt }
}

const subagent = (id: string): TranscriptItem => ({
  kind: 'subagent',
  id,
  seq: 0,
  turnId: 'turn-1',
  at: '',
  title: '',
  type: '',
  status: 'done',
  parentWaiting: false,
  startedAt: '',
})

const at = (s: number) => new Date(Date.UTC(2026, 9, 1, 12, 0, s)).toISOString()

const ids = (list: TranscriptItem[]) => list.map((item) => item.id)

const rowsOf = (list: TranscriptItem[], openTurn: string | null = null) =>
  workRows(ids(list), ItemMap.of(list), { openTurn })

describe('workRows', () => {
  it('groups every finished call and thought of one turn under its first call’s id', () => {
    const [think, read, edit] = [
      reasoning('turn-1'),
      tool({ kind: 'read' }),
      tool({ kind: 'edit' }),
    ]
    const other = tool({ kind: 'read' }, 'ok', 'turn-2')
    expect(rowsOf([think, read, edit, other])).toMatchObject([
      { id: `g:${read.id}`, members: [think.id, read.id, edit.id] },
      { id: `g:${other.id}`, members: [other.id] },
    ])
  })

  it('keeps a group’s id when a late thought lands above its calls', () => {
    const [read, edit] = [tool({ kind: 'read' }), tool({ kind: 'edit' })]
    const [before] = rowsOf([read, edit])
    const [after] = rowsOf([reasoning('turn-1'), read, edit])
    expect(after?.id).toBe(before?.id)
    expect(after?.members).toHaveLength(3)
  })

  it('names a group of thoughts alone after the first one', () => {
    const [first, second] = [reasoning('turn-1'), reasoning('turn-1')]
    expect(rowsOf([first, second])[0]?.id).toBe(`g:${first.id}`)
  })

  it.each([
    ['text', text('m:1')],
    ['a failed call', tool({ kind: 'execute' }, 'error')],
    ['a declined call', tool({ kind: 'execute' }, 'declined')],
    ['a call waiting on approval', { ...tool({ kind: 'fetch' }, 'running'), askId: 'q1' }],
    ['an answered call', { ...tool({ kind: 'fetch' }), askNote: 'Allowed' }],
    ['a subagent card', subagent('s:1')],
  ])('keeps %s outside a group', (_, breaker) => {
    const [a, b] = [tool({ kind: 'read' }), tool({ kind: 'read' })]
    expect(rowsOf([a, breaker, b]).map((row) => row.id)).toEqual([
      `g:${a.id}`,
      breaker.id,
      `g:${b.id}`,
    ])
  })

  it('marks only the last group of the open turn as open', () => {
    const list = [tool({ kind: 'read' }), text('m:1'), tool({ kind: 'read' }, 'running')]
    expect(rowsOf(list, 'turn-1').map((row) => row.open)).toEqual([undefined, undefined, true])
    expect(rowsOf(list, null).map((row) => row.open)).toEqual([undefined, undefined, undefined])
  })

  it('ends a group where the next row of its own turn starts', () => {
    const read = tool({ kind: 'read' })
    const answer = { ...text('m:1'), at: at(7) }
    const later = { ...tool({ kind: 'read' }, 'ok', 'turn-2'), at: at(9) }
    expect(rowsOf([read, answer])[0]?.until).toBe(at(7))
    expect(rowsOf([read, later])[0]?.until).toBeUndefined()
  })

  it('keeps unchanged rows identical when a later row lands', () => {
    const list = [tool({ kind: 'read' }), text('m:1'), tool({ kind: 'search' })]
    const items = ItemMap.of(list)
    const edges = { openTurn: 'turn-1' }
    const before = workRows(ids(list), items, edges)
    expect(workRows(ids(list), items, edges, before)).toBe(before)
    const after = workRows([...ids(list), 'later'], items, edges, before)
    expect(after[0]).toBe(before[0])
    expect(after[1]).toBe(before[1])
    expect(after[2]).not.toBe(before[2])
    expect(after[2]?.open).toBeUndefined()
  })

  it('names the earlier work of the same run on a group that follows a broken-out call', () => {
    const [think, read] = [reasoning('turn-1'), tool({ kind: 'read' })]
    const failed = tool({ kind: 'execute' }, 'error')
    const [edit, run] = [tool({ kind: 'edit' }), tool({ kind: 'execute' }, 'running')]
    const rows = rowsOf([think, read, failed, edit, text('m:1'), run])
    expect(rows.map((row) => row.earlier)).toEqual([
      undefined,
      undefined,
      [think.id, read.id, failed.id],
      undefined,
      undefined,
    ])
  })

  it('hides meta and plan tool rows', () => {
    const a = tool({ kind: 'read' })
    const meta = tool({ kind: 'meta', name: 'ToolSearch' })
    const plan = tool({ kind: 'plan', name: 'TaskUpdate' })
    const b = tool({ kind: 'read' })
    expect(rowsOf([a, meta, plan, b])).toEqual([{ id: `g:${a.id}`, members: [a.id, b.id] }])
  })

  it('draws a plan call a person was asked about', () => {
    const asked = { ...tool({ kind: 'plan', name: 'ExitPlanMode' }), askId: 'q1' }
    const answered = { ...tool({ kind: 'plan', name: 'ExitPlanMode' }), askNote: 'Allowed' }
    expect(rowsOf([asked, answered])).toEqual([{ id: asked.id }, { id: answered.id }])
  })
})

describe('the work before the first loaded row', () => {
  const before = { steps: 70, since: at(1) }
  const list = [
    { ...tool({ kind: 'read' }), at: at(5) },
    { ...tool({ kind: 'read' }), at: at(6) },
    text('m1'),
    { ...tool({ kind: 'read' }), at: at(8) },
    tool({ kind: 'read' }),
  ]
  const all = ids(list)
  const items = ItemMap.of(list)

  it('belongs to the first block alone', () => {
    const rows = workRows(all, items, { openTurn: null, before })
    expect(rows.map((row) => row.before)).toEqual([before, undefined, undefined])
  })

  it.each([
    [0, before],
    [1, { steps: 71, since: at(1) }],
    [2, undefined],
    [3, undefined],
    [4, { steps: 1, since: at(8) }],
  ])('grows by what is cut off at %i', (cut, want) => {
    expect(workAhead(all, items, cut, before)).toEqual(want)
  })
})

describe('workedSeconds', () => {
  it('measures from the first member to the row that follows', () =>
    expect(workedSeconds([{ ...tool({ kind: 'read' }), at: at(1) }], at(22))).toBe(21))

  it('uses a call’s own duration when nothing follows', () =>
    expect(workedSeconds([{ ...tool({ kind: 'execute', durationMs: 4000 }), at: at(1) }])).toBe(4))

  it('counts a leading thought from the start of its turn', () =>
    expect(workedSeconds([reasoning('turn-1', at(0), at(5))], at(9))).toBe(9))

  it.each([
    ['the row that follows', undefined, at(4)],
    ['a call’s own duration', 3000, undefined],
  ])('ends at %s, not at the close-time stamp of a late thought', (_, durationMs, until) => {
    const thought = reasoning('turn-1', at(0), at(60))
    const read = { ...tool({ kind: 'read', durationMs }), at: at(1) }
    expect(workedSeconds([thought, read], until)).toBe(4)
  })

  it('takes a thought’s own stamp when nothing else says when work ended', () =>
    expect(workedSeconds([reasoning('turn-1', at(0), at(5))])).toBe(5))
})
