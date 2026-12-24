import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { NewThreadFooter } from '@/features/agent/composer/new-thread-footer/new-thread-footer'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  footerEntries,
  useAutoOpened,
  useFooterValues,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { observeResizes } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'

const loads = vi.hoisted(() => ({ loadChoices: vi.fn() }))
vi.mock('@/features/agent/composer/new-thread-footer/feed/load-choices', () => loads)

const text = (id: string, label = id): SlotField => ({
  id,
  label,
  kind: { kind: 'text' },
  required: false,
})
const where: SlotField = {
  id: 'where',
  label: 'Where',
  kind: {
    kind: 'select',
    value: { kind: 'fixed', value: [{ value: 'tree', label: 'this worktree', enabled: true }] },
  },
  required: false,
  default: 'tree',
}
const git: SlotFooter = {
  extensionId: 'git',
  fields: [where, text('name', 'Name')],
  submit: 'git.create',
}
const flow: SlotFooter = {
  extensionId: 'flow',
  fields: [text('list', 'Checklist')],
  submit: 'flow.make',
}
const SETTLED: SlotFooterState = { waiting: [], didNotAnswer: [] }
const retry = vi.fn()
const SHOWN = { paneId: 'p1', draftId: 'draft-1', visible: true }

const asked = (id: string): SlotField => ({
  id,
  label: id,
  kind: { kind: 'select', value: { kind: 'fromAction', value: `git.${id}` } },
  required: true,
})
const importing: SlotFooter = {
  extensionId: 'git',
  fields: [asked('remote'), asked('base')],
  submit: 'git.create',
}

function drafting(mode: 'new' | 'import') {
  resetWindowPaneStoreForTests()
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
  windowPaneStore.setState((state) => {
    state.panes.p1!.draft = { spaceId: 's1', folderId: 'f1', parentThreadId: '', mode }
    return state
  })
}
const listed = () => screen.queryByRole('listbox')

function feed(footers: SlotFooter[], state = SETTLED) {
  act(() => useFooterFeed.setState({ footers, state, retry }))
}

function sizeRow(available: number, chip: number) {
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(available)
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return this.hasAttribute('data-footer-chip') ? chip : 10
  })
}

beforeEach(() => {
  localStorage.clear()
  loads.loadChoices.mockReset()
  loads.loadChoices.mockResolvedValue([{ value: 'main', label: 'main', enabled: true }])
  drafting('new')
  retry.mockReset()
  sizeRow(500, 60)
  useFooterValues.setState({}, true)
  useAutoOpened.setState({}, true)
})
afterEach(() => vi.restoreAllMocks())

describe('NewThreadFooter', () => {
  it('draws each contributor’s fields as chips, the owner first, with the defaults chosen', () => {
    render(<NewThreadFooter {...SHOWN} />)
    feed([git, flow])
    expect(screen.getByRole('button', { name: 'Where' }).textContent).toBe('this worktree')
    const names = screen.getAllByRole('textbox').map((box) => box.getAttribute('aria-label'))
    expect(names).toEqual(['Name', 'Checklist'])
  })

  it('keeps what is typed for the draft, to travel with it at Send', () => {
    render(<NewThreadFooter {...SHOWN} />)
    feed([git])
    fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'feat/x' } })
    expect(footerEntries('draft-1')).toEqual([
      { ext: 'git', submit: 'git.create', values: { where: 'tree', name: 'feat/x' } },
    ])
  })

  it('shows a skeleton for a contributor that has not answered, and fills in when it does', () => {
    render(<NewThreadFooter {...SHOWN} />)
    feed([], { waiting: ['git'], didNotAnswer: [] })
    expect(screen.getAllByLabelText('Loading options')).toHaveLength(1)
    feed([git])
    expect(screen.queryByLabelText('Loading options')).toBeNull()
    expect(screen.getByRole('button', { name: 'Where' })).toBeTruthy()
  })

  it('says which extension did not answer and offers a retry', async () => {
    render(<NewThreadFooter {...SHOWN} />)
    feed([], { waiting: [], didNotAnswer: [{ extensionId: 'git', name: 'Git' }] })
    expect(screen.getByRole('status').textContent).toContain('Git didn’t answer')
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(retry).toHaveBeenCalledOnce()
  })

  it('opens the first required asked list of an import by itself, asking once', async () => {
    drafting('import')
    render(<NewThreadFooter {...SHOWN} />)
    feed([importing])

    expect(await screen.findByRole('option', { name: 'main' })).toBeTruthy()
    expect(loads.loadChoices).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ action: 'git.remote' }),
    )
  })

  it.each([
    ['Escape', () => userEvent.keyboard('{Escape}')],
    ['a press outside', () => userEvent.click(document.body)],
  ])('stays closed once %s closed it, on this card and after', async (_name, dismiss) => {
    drafting('import')
    const first = render(<NewThreadFooter {...SHOWN} />)
    feed([importing])
    await screen.findByRole('option', { name: 'main' })

    await dismiss()
    await waitFor(() => expect(listed()).toBeNull())
    first.unmount()
    render(<NewThreadFooter {...SHOWN} />)

    expect(screen.getByRole('button', { name: 'remote' })).toBeTruthy()
    expect(listed()).toBeNull()
    expect(loads.loadChoices).toHaveBeenCalledOnce()
  })

  it.each([
    ['a new thread', 'new', {}, true],
    ['a card out of sight', 'import', {}, false],
    ['a list that already has a value', 'import', { remote: 'main', base: 'main' }, true],
  ] as const)('opens nothing by itself for %s', (_name, mode, values, visible) => {
    drafting(mode)
    useFooterValues.setState({ [SHOWN.draftId]: { git: values } })
    render(<NewThreadFooter {...SHOWN} visible={visible} />)
    feed([importing])

    expect(listed()).toBeNull()
    expect(loads.loadChoices).not.toHaveBeenCalled()
  })

  it('opens +N as well when the list to open is under it, and keeps it while picking', async () => {
    sizeRow(20, 60)
    drafting('import')
    render(<NewThreadFooter {...SHOWN} />)
    feed([importing])

    const search = await screen.findByRole('textbox', { name: 'Search remote' })
    await waitFor(() => expect(search).toHaveFocus())
    await userEvent.click(screen.getByRole('option', { name: 'main' }))

    expect(document.querySelector('[data-slot="popover-popup"]')).not.toBeNull()
    expect(loads.loadChoices).toHaveBeenCalledOnce()
    expect(footerEntries(SHOWN.draftId)[0]?.values.remote).toBe('main')
  })

  it('opens no +N when the list to open fits and only later chips overflow', async () => {
    sizeRow(130, 60)
    drafting('import')
    render(<NewThreadFooter {...SHOWN} />)
    feed([{ ...importing, fields: [...importing.fields, text('t1'), text('t2')] }])

    await screen.findByRole('option', { name: 'main' })

    const more = screen.getByRole('button', { name: /more$/ })
    expect(more.getAttribute('aria-expanded')).toBe('false')
  })

  it('opens the list under +N once a card out of sight is shown', async () => {
    sizeRow(20, 60)
    drafting('import')
    const view = render(<NewThreadFooter {...SHOWN} visible={false} />)
    feed([importing])
    expect(listed()).toBeNull()

    view.rerender(<NewThreadFooter {...SHOWN} />)

    expect(await screen.findByRole('option', { name: 'main' })).toBeTruthy()
    expect(loads.loadChoices).toHaveBeenCalledOnce()
  })

  it('keeps +N open while a switch in it reveals another field', async () => {
    sizeRow(20, 60)
    const lock: SlotField = {
      id: 'lock',
      label: 'Lock',
      kind: { kind: 'toggle', value: false },
      required: false,
    }
    const reason: SlotField = { ...text('reason', 'Reason'), showIf: ['lock', 'true'] }
    render(<NewThreadFooter {...SHOWN} />)
    feed([{ ...git, fields: [lock, reason] }])
    await userEvent.click(screen.getByRole('button', { name: '1 more' }))

    await userEvent.click(await screen.findByRole('switch', { name: 'Lock' }))

    expect(screen.getByRole('button', { name: '2 more' }).getAttribute('aria-expanded')).toBe(
      'true',
    )
    expect(document.body).not.toHaveFocus()
  })

  it.each([
    ['being typed as the list loads', () => {}, true],
    ['typed before the list opened', () => writeDraft('draft-1', 'fix it'), false],
  ])('leaves the keyboard in a message %s under +N', async (_name, prepare, typesNow) => {
    let answer: (list: unknown[]) => void = () => {}
    loads.loadChoices.mockReturnValue(new Promise((resolve) => (answer = resolve)))
    sizeRow(20, 60)
    drafting('import')
    prepare()
    render(<textarea aria-label="Message" />)
    const message = screen.getByRole('textbox', { name: 'Message' })
    message.focus()
    render(<NewThreadFooter {...SHOWN} />)
    feed([importing])
    const frame = () => act(() => new Promise((done) => window.requestAnimationFrame(done)))
    await frame()
    if (typesNow) fireEvent(message, new InputEvent('beforeinput', { bubbles: true }))

    await act(async () => answer([{ value: 'main', label: 'main', enabled: true }]))
    await frame()

    expect(screen.getByRole('option', { name: 'main' })).toBeTruthy()
    expect(message).toHaveFocus()
  })

  it('moves the keyboard to +N when what was picked no longer fits', async () => {
    const observed = observeResizes()
    render(<NewThreadFooter {...SHOWN} />)
    feed([git])
    const chip = screen.getByRole('button', { name: 'Where' })
    chip.focus()

    sizeRow(20, 60)
    act(() => observed.get(chip.closest('[data-footer-chip]')!)!([], {} as ResizeObserver))

    expect(document.activeElement).toBe(screen.getByRole('button', { name: /more$/ }))
    vi.unstubAllGlobals()
  })

  it.each([
    ['collapses the chips that do not fit under +N', 100, 2],
    ['has no overflow chip when everything fits', 500, 0],
  ])('%s', async (_name, width, hidden) => {
    sizeRow(width, 60)
    render(<NewThreadFooter {...SHOWN} />)
    feed([git, flow])
    expect(screen.queryAllByRole('button', { name: /more$/ })).toHaveLength(hidden ? 1 : 0)
    if (!hidden) return
    await userEvent.click(screen.getByRole('button', { name: `${hidden} more` }))
    expect(await screen.findAllByRole('textbox', { name: 'Checklist' })).not.toHaveLength(0)
  })
})
