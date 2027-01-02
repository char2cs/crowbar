import { describe, expect, it } from 'vitest'
import { rowMenu } from '@/features/window/space-rows/row-menu'
import type { RowFacts } from '@/features/window/space-rows/row-facts'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { git, pushed } from '@/__tests__/__fixtures__/entities/git-extension'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

type MenuContext = Parameters<typeof rowMenu>[2]

const row = (over: Partial<SidebarRow> = {}): SidebarRow => ({
  id: 't',
  kind: 'chat',
  parentId: null,
  order: 0,
  label: 'Fix pricing',
  workspaceId: 't',
  working: false,
  hasView: false,
  ...over,
})

const facts = (over: Partial<RowFacts> = {}): RowFacts => ({
  thread: threadRecord({ thread: 't' }),
  owner: null,
  ownerOff: false,
  ready: true,
  failed: false,
  locked: false,
  decorations: [],
  ...over,
})

const context: MenuContext = {
  contributions: [git],
  moving: false,
  running: undefined,
  removal: { takes: false, keeps: false },
}

const owned = (over: Partial<RowFacts> = {}) =>
  facts({ owner: 'git', folder: folderRecord({ id: 'w', owner: 'git', path: '/w' }), ...over })

const folder = row({ kind: 'folder', label: 'Ideas' })

const ids = (held: RowFacts, over: Partial<SidebarRow> = {}, at: Partial<MenuContext> = {}) =>
  rowMenu(row(over), held, { ...context, ...at }).map((action) => action.id)

const running = {
  hostId: 'local',
  chatId: 't',
  title: 'Fix pricing',
  viewers: 0,
} as MenuContext['running']

describe('rowMenu', () => {
  it('offers a plain thread the core actions, the destructive one last', () => {
    expect(rowMenu(row(), facts(), context)).toEqual([
      {
        id: 'new-thread',
        title: 'New thread',
        icon: 'ArrowElbowDownRight',
        destructive: false,
        enabled: true,
        confirm: null,
      },
      expect.objectContaining({ id: 'rename', icon: 'PencilSimpleLine' }),
      expect.objectContaining({ id: 'new-folder', icon: 'Folder' }),
      {
        id: 'remove',
        title: 'Remove',
        icon: 'Trash',
        destructive: true,
        enabled: true,
        confirm: { title: 'Remove thread?', message: 'Fix pricing' },
      },
    ])
  })

  it('says what becomes of a removed folder’s insides', () => {
    const menu = rowMenu(folder, facts({ folder: folderRecord({ id: 't' }) }), context)
    expect(menu.at(-1)?.confirm).toEqual({
      title: 'Remove folder?',
      message: 'Ideas\n\nWhat is inside moves up a level.',
    })
  })

  it.each([
    [{ takes: true, keeps: false }, 'The threads below it are removed too.'],
    [{ takes: false, keeps: true }, 'Threads with their own folder move up a level.'],
    [
      { takes: true, keeps: true },
      'The threads below it are removed too. Threads with their own folder move up a level.',
    ],
  ])('says what goes with a removed thread and what stays: %o', (removal, said) => {
    const menu = rowMenu(row(), facts(), { ...context, removal })
    expect(menu.at(-1)?.confirm?.message).toBe(`Fix pricing\n\n${said}`)
  })

  it('offers Cancel move and Kill agent only while they apply', () => {
    expect(ids(facts(), {}, { moving: true, running })).toEqual([
      'new-thread',
      'rename',
      'new-folder',
      'cancel-move',
      'kill-agent',
      'remove',
    ])
    const kill = rowMenu(row(), facts(), { ...context, running }).find((a) => a.id === 'kill-agent')
    expect(kill).toMatchObject({
      destructive: true,
      icon: 'Prohibit',
      confirm: { title: 'Kill the agent on “Fix pricing”?' },
    })
    expect(ids(facts(), { kind: 'folder' }, { running })).not.toContain('kill-agent')
  })

  it('offers a thread item on a plain thread, and not on a folder, a worktree or a thread moving', () => {
    const move = { ...git, actions: [{ ...git.actions[4]!, id: 'git.move', on: 'thread' }] }
    const offers = (held: RowFacts, over: Partial<SidebarRow> = {}) =>
      ids(held, over, { contributions: [move] }).includes('git.move')
    const moving = facts({ thread: threadRecord({ thread: 't', pendingMove: 'branch:/w' }) })
    expect(offers(facts())).toBe(true)
    expect(offers(facts({ folder: folderRecord({ id: 't' }) }), { kind: 'folder' })).toBe(false)
    expect(offers(owned())).toBe(false)
    expect(offers(moving)).toBe(false)
  })

  it('leaves a worktree’s removal to its extension', () => {
    const held = owned({ decorations: pushed([{ id: 'git.discard' }, { id: 'git.lock' }]) })
    expect(ids(held)).toEqual(['new-thread', 'rename', 'new-folder', 'git.lock', 'git.discard'])
  })

  it.each([
    ['no Rename on a locked row', owned({ locked: true }), ['new-thread', 'new-folder']],
    ['no thread on a failed folder', owned({ failed: true }), ['rename', 'new-folder']],
    [
      'no thread on a folder without a checkout',
      owned({ folder: folderRecord({ id: 'w', owner: 'git' }) }),
      ['rename', 'new-folder'],
    ],
    ['nothing on a row still being made', facts({ ready: false }), []],
  ])('has %s', (_, held, expected) => {
    expect(ids(held)).toEqual(expected)
  })

  it('keeps a switched-off extension’s folder from being renamed or added to', () => {
    const menu = rowMenu(folder, owned({ ownerOff: true }), context)
    expect(menu.map((a) => [a.id, a.enabled])).toEqual([
      ['new-thread', true],
      ['rename', false],
    ])
  })

  it('places an item before the core item it names', () => {
    const early = { ...git, actions: [{ ...git.actions[4]!, order: 'before:new-folder' }] }
    const held = owned({ decorations: pushed([{ id: 'git.lock' }]) })
    expect(ids(held, {}, { contributions: [early] })).toEqual([
      'new-thread',
      'rename',
      'git.lock',
      'new-folder',
    ])
  })
})

describe('a repository row’s menu', () => {
  it('has Delete Repo, last with the destructive items', () => {
    const repository = owned({ decorations: pushed([{ id: 'git.remove' }]) })
    const menu = rowMenu(row({ id: 'w', kind: 'folder', label: 'crowbar' }), repository, context)

    expect(menu.at(-1)).toMatchObject({
      id: 'git.remove',
      title: 'Delete Repo',
      icon: 'Trash',
      destructive: true,
      confirm: null,
    })
  })
})
