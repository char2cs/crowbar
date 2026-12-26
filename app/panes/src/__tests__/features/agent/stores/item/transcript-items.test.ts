import { describe, expect, it } from 'vitest'
import type { PlanItem } from '@/features/agent/api/row/plan-item'
import type { RowBodies } from '@/features/agent/api/row/row-bodies'
import { toolStatus, upsertPlan } from '@/features/agent/stores/item/transcript-items'

type ToolBody = RowBodies['tool_call']

const body = (fields: Partial<ToolBody>) =>
  ({ toolId: 't', name: 'Read', kind: 'read', ...fields }) as ToolBody
const step = (id: string, status = 'pending') => ({ id, text: id, status }) as unknown as PlanItem

describe('toolStatus', () => {
  it.each<[string, Partial<ToolBody>, string | undefined, string]>([
    ['a started call is running', { phase: 'pre' }, undefined, 'running'],
    ['a started call keeps what it had', { phase: 'pre' }, 'ok', 'ok'],
    ['a finished call is ok', { phase: 'post' }, 'running', 'ok'],
    [
      'a finished call that reports an error is an error',
      { phase: 'post', status: 'error' },
      'running',
      'error',
    ],
    [
      'an interrupted failure is interrupted',
      { phase: 'fail', interrupted: true },
      'running',
      'interrupted',
    ],
    [
      'a declined failure is declined',
      { phase: 'fail', status: 'declined' },
      'running',
      'declined',
    ],
    ['any other failure is an error', { phase: 'fail' }, 'running', 'error'],
  ])('%s', (_name, fields, prev, expected) => {
    expect(toolStatus(body(fields), prev as never)).toBe(expected)
  })
})

describe('upsertPlan', () => {
  it.each([
    ['drops a step marked removed', [step('a', 'removed')]],
    ['ignores a removed step it never had', [step('a', 'removed'), step('z', 'removed')]],
  ])('%s', (_name, next) => {
    expect(upsertPlan([step('a'), step('b')], next)).toEqual([step('b')])
  })

  it('appends steps it has not seen and replaces the ones it has', () => {
    const next = [step('a', 'done'), step('c')]
    expect(upsertPlan([step('a'), step('b')], next)).toEqual([
      step('a', 'done'),
      step('b'),
      step('c'),
    ])
  })

  it('does not change the plan it was given', () => {
    const items = [step('a')]
    upsertPlan(items, [step('b')])
    expect(items).toEqual([step('a')])
  })
})
