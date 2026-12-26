import { describe, expect, it } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import {
  effortLabel,
  effortLevelsFor,
  resolveEffort,
} from '@/features/agent/controls/model/agent-selection-efforts'

const provider = {
  effortSelect: true,
  efforts: { opus: ['low', 'high'], haiku: [] },
} as unknown as AgentProvider

describe('effortLevelsFor', () => {
  it.each([
    { name: 'lists the model’s own levels', provider, model: 'opus', levels: ['low', 'high'] },
    { name: 'lists none for a model without any', provider, model: 'sonnet', levels: [] },
    { name: 'lists none without a provider', provider: undefined, model: 'opus', levels: [] },
    {
      name: 'lists none where the provider offers no effort choice',
      provider: { ...provider, effortSelect: false } as AgentProvider,
      model: 'opus',
      levels: [],
    },
  ])('$name', ({ provider: from, model, levels }) => {
    expect(effortLevelsFor(from, model)).toEqual(levels)
  })
})

describe('resolveEffort', () => {
  it.each([
    { current: 'high', model: 'opus', resolved: 'high' },
    { current: 'max', model: 'opus', resolved: 'low' },
    { current: '', model: 'opus', resolved: 'low' },
    { current: 'high', model: 'haiku', resolved: '' },
  ])('keeps or replaces $current on $model with "$resolved"', ({ current, model, resolved }) => {
    expect(resolveEffort(provider, model, current)).toBe(resolved)
  })
})

describe('effortLabel', () => {
  it.each([
    ['xhigh', 'XHigh'],
    ['medium', 'Medium'],
    ['', ''],
  ])('writes %s as %s', (level, label) => {
    expect(effortLabel(level)).toBe(label)
  })
})
