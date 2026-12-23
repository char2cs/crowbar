import { describe, expect, it } from 'vitest'
import {
  asking,
  contributorsOf,
  footersOf,
  lapsed,
  stateOf,
} from '@/features/agent/composer/new-thread-footer/slot-pull/footer-answers'

const fixed = [{ value: 'here', label: 'This worktree', enabled: true }]
const base = { id: 'a', label: 'A', required: false }

const answerWith = (field: { kind: string } & Record<string, unknown>) => ({
  extension: 'git',
  status: 'ready',
  footer: { submit: 'git.create', fields: [{ ...base, ...field }] },
})

const pending = { extension: 'git', status: 'pending' }
const nameOf = (id: string) => id.toUpperCase()

describe('footer answers', () => {
  it.each([
    ['text', { kind: 'text' }, { kind: 'text' }],
    ['toggle', { kind: 'toggle', toggle: true }, { kind: 'toggle', value: true }],
    ['an unset toggle', { kind: 'toggle' }, { kind: 'toggle', value: false }],
    [
      'select of fixed options',
      { kind: 'select', options: fixed },
      { kind: 'select', value: { kind: 'fixed', value: fixed } },
    ],
    [
      'multiselect from an action',
      { kind: 'multiselect', optionsAction: 'git.branches' },
      { kind: 'multiselect', value: { kind: 'fromAction', value: 'git.branches' } },
    ],
  ])('draws %s', (_name, field, kind) => {
    const [footer] = footersOf(contributorsOf([answerWith(field)]))
    expect(footer?.fields[0]?.kind).toEqual(kind)
  })

  it('keeps a show-if rule as a pair and drops a field of an unknown kind', () => {
    const rule = { kind: 'text', showIf: { field: 'where', value: 'here' } }
    const [shown] = footersOf(contributorsOf([answerWith(rule)]))
    const [unknown] = footersOf(contributorsOf([answerWith({ kind: 'sparkly' })]))

    expect(shown?.fields[0]?.showIf).toEqual(['where', 'here'])
    expect(unknown?.fields).toEqual([])
  })

  it.each([
    ['pending', ['git'], []],
    ['timed-out', [], ['git']],
    ['failed', [], ['git']],
    ['sparkling', [], []],
    ['ready', [], []],
  ])('reads a %s answer without a footer', (status, waiting, silent) => {
    const state = stateOf(contributorsOf([{ extension: 'git', status }]), nameOf)
    expect(state.waiting).toEqual(waiting)
    expect(state.didNotAnswer.map((held) => held.extensionId)).toEqual(silent)
  })

  it('moves a waiting contributor to silent and back', () => {
    const silent = lapsed(contributorsOf([pending]))

    expect(stateOf(silent, nameOf).didNotAnswer).toEqual([{ extensionId: 'git', name: 'GIT' }])
    expect(stateOf(asking(silent), nameOf).waiting).toEqual(['git'])
  })
})
