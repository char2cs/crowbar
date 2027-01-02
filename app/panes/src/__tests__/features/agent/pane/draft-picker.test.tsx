import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import * as promote from '@/components/layout/draft/draft-promote'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import * as files from '@/features/files/file-tree-api'
import * as reads from '@/features/agent/api/chat/agent-chat-reads'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'
import * as status from '@/features/hosts/lib/probe/host-status'
import {
  box,
  boxText,
  grabbed,
  pane,
  pressSend,
  type,
} from '@/__tests__/__fixtures__/composer/draft-chat-pane'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const providers = vi.hoisted(() => ({ list: [] as unknown[] }))

vi.mock('@/features/agent/hooks/pane/use-pane-providers', () => ({
  usePaneProviders: () => providers.list,
}))

const file = (path: string) => ({
  name: path,
  path,
  isDir: false,
  isDirectory: false,
  isFile: true,
})

function choose(spaceId: string) {
  windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', {
    spaceId,
    folderId: '',
    parentThreadId: '',
    mode: 'new',
  })
}

const caretBack = () => act(async () => grabbed.editor!.tf.select(grabbed.editor!.api.end([0])!))
const option = (name: RegExp) => screen.findByRole('option', { name })
const plus = async (item: RegExp) => {
  await userEvent.click(screen.getByRole('button', { name: 'Add to this message' }))
  await userEvent.click(await screen.findByRole('menuitem', { name: item }))
}

beforeEach(() => {
  setDevice('computer')
  localStorage.clear()
  vi.restoreAllMocks()
  useDraftSendingStore.setState({}, true)
  resetWindowPaneStoreForTests()
  resetEntities()
  providers.list = []
  seedProjects([projectDTO({ id: 'p1', name: 'Shop' })])
  seedHomeTree('p1', {
    chats: [{ id: 't1', title: 'Boats', order: 0, repoId: '', createdAt: '2026-01-01T00:00:00Z' }],
  })
  vi.spyOn(files, 'fetchFileTree').mockResolvedValue([file('notes.md')])
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
  choose('p1')
})

describe('mentions in a thread not yet started', () => {
  it('lists the files of the chosen place and then its computer’s threads on @', async () => {
    render(pane())

    await type('@')

    await option(/notes\.md/)
    expect(screen.getAllByRole('option').map((row) => row.textContent)).toEqual([
      expect.stringContaining('notes.md'),
      expect.stringContaining('Boats'),
    ])
    expect(files.fetchFileTree).toHaveBeenCalledWith('p1', undefined)
  })

  it.each([
    ['a file', /notes\.md/, /@notes\.md/],
    ['a thread', /Boats/, /\[Boats\]\(.*t1.*\)/],
  ])('puts %s picked from the list into the message', async (_case, row, written) => {
    render(pane())
    await type('@')

    fireEvent.click(await option(row))

    expect(boxText()).toMatch(written)
    expect(box()).toHaveTextContent(row)
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('takes the highlighted row on Enter and closes on Escape, keeping the draft', async () => {
    const onDismiss = vi.fn()
    render(pane({ onDismiss }))
    Object.defineProperty(box(), 'isContentEditable', { value: true, configurable: true })
    await type('@')
    await option(/notes\.md/)

    await caretBack()
    fireEvent.keyDown(box(), { key: 'ArrowDown' })
    await caretBack()
    fireEvent.keyDown(box(), { key: 'Enter' })
    expect(boxText()).toContain('[Boats]')

    await type('@')
    await option(/notes\.md/)
    fireEvent.keyDown(box(), { key: 'Escape' })
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(onDismiss).not.toHaveBeenCalled()
  })

  it.each([
    ['Mention a file', /notes\.md/, 2],
    ['Another thread', /Boats/, 1],
  ])('offers the list from the plus: %s', async (item, row, rows) => {
    render(pane())

    await plus(new RegExp(item))

    await option(row)
    expect(screen.getAllByRole('option')).toHaveLength(rows)
  })

  it('sends the thread it mentions with the first message', async () => {
    const sent = vi.spyOn(promote, 'promoteDraftThread').mockResolvedValue(true)
    render(pane())
    await type('@')
    fireEvent.click(await option(/Boats/))

    await pressSend()

    expect(sent.mock.calls[0]?.[1].text).toMatch(/\[Boats\]\(.*t1.*\)/)
  })

  it.each([
    ['no place is chosen', () => choose(''), /choose a place/i],
    [
      'the computer is away',
      () => void vi.spyOn(status, 'hostStatusOf').mockReturnValue('down'),
      /can’t be reached/i,
    ],
  ])('says so when %s, and offers nothing', async (_case, arrange, words) => {
    arrange()
    render(pane())

    Object.defineProperty(box(), 'isContentEditable', { value: true, configurable: true })
    await type('@')

    await waitFor(() => expect(screen.getByText(words)).toBeInTheDocument())
    expect(screen.queryByRole('option')).toBeNull()
    expect(files.fetchFileTree).not.toHaveBeenCalled()
    await caretBack()
    fireEvent.keyDown(box(), { key: 'Escape' })
    expect(screen.queryByText(words)).toBeNull()
  })
})

describe('commands in a thread not yet started', () => {
  const command = (name: string) => ({
    id: name,
    kind: 'builtin' as const,
    label: `/${name}`,
    description: `Does ${name}`,
    insertText: `/${name} `,
    source: '',
  })
  const answers = (completeness: 'declared' | 'complete', ...names: string[]) =>
    vi.spyOn(reads, 'getPlaceSlashCatalog').mockResolvedValue({
      providerId: 'agent-a',
      completeness,
      items: names.map(command),
      warnings: [],
    })
  const keyable = () =>
    Object.defineProperty(box(), 'isContentEditable', { value: true, configurable: true })

  beforeEach(() => {
    providers.list = [provider('agent-a', 'Agent A')]
  })

  it('lists the place’s commands on / and writes the one taken with Enter', async () => {
    const asked = answers('declared', 'compact', 'ship')
    render(pane())
    keyable()

    await type('/sh')
    await option(/ship/)
    await caretBack()
    fireEvent.keyDown(box(), { key: 'Enter' })

    expect(asked).toHaveBeenCalledWith('p1', 'agent-a', expect.any(AbortSignal))
    expect(boxText()).toBe('/ship')
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('offers them from the plus', async () => {
    answers('declared', 'compact')
    render(pane())

    await plus(/Run a command/)

    expect(await option(/compact/)).toBeInTheDocument()
  })

  it.each([
    ['there are more', answers.bind(null, 'declared', 'compact'), /more commands are listed once/i],
    ['none is known yet', answers.bind(null, 'declared'), /^commands are listed once the thread/i],
    ['the agent has none', answers.bind(null, 'complete'), /this agent has no commands/i],
    [
      'the list can’t be read',
      () => vi.spyOn(reads, 'getPlaceSlashCatalog').mockRejectedValue(new Error('no')),
      /couldn’t be listed/i,
    ],
    ['no place is chosen', () => void choose(''), /choose a place to list its commands/i],
    [
      'the computer is away',
      () => void vi.spyOn(status, 'hostStatusOf').mockReturnValue('down'),
      /can’t be reached/i,
    ],
  ])('says so when %s', async (_case, arrange, words) => {
    arrange()
    render(pane())

    await type('/')

    expect(await screen.findByText(words)).toBeInTheDocument()
  })

  it('sends a / it knows nothing of as it was typed', async () => {
    answers('declared')
    const sent = vi.spyOn(promote, 'promoteDraftThread').mockResolvedValue(true)
    render(pane())
    await type('/my-skill now')

    await pressSend()

    expect(sent.mock.calls[0]?.[1].text).toBe('/my-skill now')
  })
})
