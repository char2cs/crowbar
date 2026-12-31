import { describe, expect, it } from 'vitest'
import { askItem } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import {
  refusalsOf,
  refuses,
  takesWordsInstead,
} from '@/features/agent/composer/choice/ask/refusal'

const ALLOW = { id: 'yes', label: 'Allow', kind: 'allow' }
const DENY = { id: 'no', label: 'Deny', kind: 'deny' }
const PERMISSION: Partial<AgentChoice> = {
  kind: 'tool_permission',
  answerable: true,
  options: [ALLOW, DENY, { ...DENY, id: 'never' }],
}

describe('a refusal', () => {
  it.each([
    { name: 'a permission', choice: PERMISSION, refusals: ['no'] },
    { name: 'one without a no', choice: { ...PERMISSION, options: [ALLOW] }, refusals: [] },
    { name: 'one answered elsewhere', choice: { ...PERMISSION, answerable: false }, refusals: [] },
    {
      name: 'a question',
      choice: { ...PERMISSION, kind: 'question' as AgentChoice['kind'] },
      refusals: [],
    },
  ])('of $name is $refusals', ({ choice, refusals }) => {
    const ask = askItem(choice)
    expect(refusalsOf(ask)).toEqual(refusals)
    expect(takesWordsInstead([ask])).toBe(refusals.length > 0)
  })

  it('stands for every ask or for none', () => {
    const permission = askItem(PERMISSION)
    expect(takesWordsInstead([])).toBe(false)
    expect(takesWordsInstead([permission, askItem({ ...PERMISSION, options: [ALLOW] })])).toBe(
      false,
    )
  })

  it('is told by the kind of the option', () => {
    expect([ALLOW, DENY, { ...DENY, kind: 'decline' }].map(refuses)).toEqual([false, true, true])
  })
})
