import { describe, expect, it } from 'vitest'
import { rowActions } from '@/features/window/space-rows/extension-row-actions'
import { git, pushed } from '@/__tests__/__fixtures__/entities/git-extension'

type ActionSubject = Parameters<typeof rowActions>[1]

const subject = (over: Partial<ActionSubject> = {}): ActionSubject => ({
  label: 'feature',
  owner: 'git',
  retryable: false,
  decorations: [],
  ...over,
})

const ids = (over: Partial<ActionSubject>) => rowActions([git], subject(over)).map((a) => a.id)
const only = (over: Partial<ActionSubject>) => rowActions([git], subject(over))[0]

const detached = {
  extensionId: 'git',
  label: 'Detach main',
  enabled: false,
  icon: 'LinkBreak',
  destructive: false,
  confirm: { title: 'Detach to manage main', message: '/w will move to a detached HEAD.' },
}

describe('rowActions', () => {
  it.each([
    ['nothing pushed', [], []],
    ['a stated action', [{ id: 'git.lock' }], ['git.lock']],
    [
      'the manifest’s order, not the push’s',
      [{ id: 'git.unlock' }, { id: 'git.detach' }],
      ['git.detach', 'git.unlock'],
    ],
    ['a modal that opens only on work at risk', [{ id: 'git.discard' }], ['git.discard']],
    ['a modal without `when`', [{ id: 'git.remove' }], ['git.remove']],
    [
      'a new thread',
      [{ id: 'git.import' }, { id: 'git.import-branches' }],
      ['git.import', 'git.import-branches'],
    ],
    ['a space item', [{ id: 'git.add-repo' }], []],
  ])('lists %s', (_, states, expected) => {
    expect(ids({ decorations: pushed(states) })).toEqual(expected)
  })

  it.each([
    ['a flow', { flow: 'new-workflow' }, []],
    ['a flow in a mode', { mode: 'new', flow: 'new-workflow' }, []],
    ['a mode alone', { mode: 'new' }, ['git.lock']],
  ])('lists an action beginning %s only when a phone can follow it', (_, newThread, expected) => {
    const lock = git.actions[4]!
    const opens = { modal: '', onClose: '', when: '', ideTab: '', sidebar: '', newThread }
    const declared = { ...git, actions: [{ ...lock, on: 'always', opens }] }
    expect(rowActions([declared], subject()).map((a) => a.id)).toEqual(expected)
  })

  it('says what a declared action opens', () => {
    expect(only({ decorations: pushed([{ id: 'git.import' }]) })?.opens?.newThread).toEqual({
      mode: 'import',
    })
    expect(only({ decorations: pushed([{ id: 'git.lock' }]) })?.opens).toBeUndefined()
  })

  it('lists no action that opens a flow', () => {
    const imports = git.actions.find((action) => action.id === 'git.import')!
    const flowing = { ...imports, opens: { ...imports.opens!, newThread: { flow: 'new' } } }
    const about = subject({ decorations: pushed([{ id: 'git.import' }]) })

    expect(rowActions([{ ...git, actions: [flowing] }], about)).toEqual([])
  })

  it('asks nothing before opening a dialog that is its own confirmation', () => {
    expect(only({ decorations: pushed([{ id: 'git.remove' }]) })).toMatchObject({
      destructive: true,
      confirm: null,
    })
  })

  it('ignores a state another extension pushed', () => {
    expect(ids({ decorations: pushed([{ id: 'git.lock' }], 'flow') })).toEqual([])
  })

  it('shows an owned action only on its owner’s row and an always action on every row', () => {
    const declared = (on: string) => ({
      ...git,
      actions: [{ ...git.actions[4]!, on }],
    })
    const shown = (on: string, owner: string | null) =>
      rowActions([declared(on)], subject({ owner })).map((a) => a.id)
    expect(shown('owned', 'git')).toEqual(['git.lock'])
    expect(shown('owned', 'flow')).toEqual([])
    expect(shown('owned', null)).toEqual([])
    expect(shown('always', null)).toEqual(['git.lock'])
  })

  it('takes the pushed label and enabled, and fills the confirm from the params', () => {
    const state = {
      id: 'git.detach',
      enabled: false,
      label: 'Detach main',
      params: [
        ['branch', 'main'],
        ['checkout', '/w'],
      ],
    }
    expect(only({ decorations: pushed([state]) })).toMatchObject(detached)
    expect(only({ decorations: pushed([state]) })?.confirm?.confirmLabel).toBe('Detach')
  })

  it('makes a held action destructive, confirmed by a title built from its label and row', () => {
    expect(only({ decorations: pushed([{ id: 'git.discard' }]) })).toMatchObject({
      destructive: true,
      hold: true,
      enabled: true,
      icon: 'X',
      confirm: { title: 'Discard feature?', message: '' },
    })
  })

  it('draws no icon for a declaration without one', () => {
    const bare = { ...git, actions: [{ ...git.actions[4]!, icon: '' }] }
    const [lock] = rowActions([bare], subject({ decorations: pushed([{ id: 'git.lock' }]) }))
    expect(lock!.icon).toBe('')
  })

  it('offers the owner’s retry on a folder the daemon failed, while the owner says nothing', () => {
    expect(ids({ retryable: true })).toEqual(['git.retry'])
    expect(ids({ retryable: true, owner: 'flow' })).toEqual([])
    expect(ids({ retryable: true, decorations: pushed([{ id: 'git.lock' }]) })).toEqual([
      'git.lock',
    ])
  })
})
