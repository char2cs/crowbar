import { beforeEach, describe, expect, it } from 'vitest'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  footerEntries,
  forgetFooterValues,
  resolvedValue,
  setFooterValue,
  useFooterValues,
  visibleFields,
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/new-thread-footer/footer-values.test.ts
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import type { SlotField } from '@/sdk/slot/field/slot-field'
=======
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import type { SlotField } from '@/sdk/slot/field/slot-field'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/new-thread-footer/feed/footer-values.test.ts

const field = (over: Partial<SlotField> & Pick<SlotField, 'id' | 'kind'>): SlotField => ({
  label: over.id,
  required: false,
  ...over,
})
const where = field({ id: 'where', kind: { kind: 'text' }, default: 'worktree' })
const name = field({ id: 'name', kind: { kind: 'text' }, showIf: ['where', 'branch'] })

beforeEach(() => {
  useFooterValues.setState({}, true)
  useFooterFeed.setState({
    footers: [{ extensionId: 'git', fields: [where, name], submit: 'git.create' }],
  })
})

describe('resolvedValue', () => {
  it.each([
    ['a chosen value wins', where, 'branch', 'branch'],
    ['text falls back to its default', where, undefined, 'worktree'],
    ['text without a default is empty', name, undefined, ''],
    [
      'a toggle starts at its declared state',
      field({ id: 't', kind: { kind: 'toggle', value: true } }),
      undefined,
      true,
    ],
    [
      'a toggle default overrides the declared state',
      field({ id: 't', kind: { kind: 'toggle', value: true }, default: 'false' }),
      undefined,
      false,
    ],
    [
      'a multiselect starts empty',
      field({ id: 'm', kind: { kind: 'multiselect', value: { kind: 'fixed', value: [] } } }),
      undefined,
      [],
    ],
    [
      'a multiselect default is its first pick',
      field({
        id: 'm',
        kind: { kind: 'multiselect', value: { kind: 'fixed', value: [] } },
        default: 'a',
      }),
      undefined,
      ['a'],
    ],
  ])('%s', (_name, subject, chosen, expected) => {
    expect(resolvedValue(subject, chosen)).toEqual(expected)
  })
})

describe('visibleFields', () => {
  it.each([
    ['a field that depends on another is hidden until it matches', undefined, ['where']],
    ['and shown once it does', { where: 'branch' }, ['where', 'name']],
  ])('%s', (_name, chosen, ids) => {
    expect(visibleFields([where, name], chosen).map((f) => f.id)).toEqual(ids)
  })

  it('hides a field that depends on a field that is not there', () => {
    expect(visibleFields([name], undefined)).toEqual([])
  })
})

describe('footerEntries', () => {
  it('sends each contributor its submit with the chosen and default values of the shown fields', () => {
    expect(footerEntries('d1')).toEqual([
      { ext: 'git', submit: 'git.create', values: { where: 'worktree' } },
    ])
    setFooterValue('d1', 'git', 'where', 'branch')
    setFooterValue('d1', 'git', 'name', 'feat/x')
    expect(footerEntries('d1')).toEqual([
      { ext: 'git', submit: 'git.create', values: { where: 'branch', name: 'feat/x' } },
    ])
  })

  it('forgets what a draft held once it is gone', () => {
    setFooterValue('d1', 'git', 'where', 'branch')
    forgetFooterValues('d1')
    expect(footerEntries('d1')[0]?.values).toEqual({ where: 'worktree' })
  })
})
