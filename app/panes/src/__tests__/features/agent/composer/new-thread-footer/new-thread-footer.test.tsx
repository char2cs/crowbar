import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { NewThreadFooter } from '@/features/agent/composer/new-thread-footer/new-thread-footer'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  footerEntries,
  forgetFooterValues,
  setFooterValue,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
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
const SHOWN = { paneId: 'p1', draftId: 'draft-1', visible: true, onSettled: vi.fn() }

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

beforeEach(() => {
  localStorage.clear()
  loads.loadChoices.mockReset()
  loads.loadChoices.mockResolvedValue([{ value: 'main', label: 'main', enabled: true }])
  drafting('new')
  retry.mockReset()
  useFooterFeed.setState({ footers: [], state: SETTLED })
  forgetFooterValues(SHOWN.draftId)
})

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

  it('opens it again when the import is chosen again, also for a card that stayed', async () => {
    drafting('import')
    render(<NewThreadFooter {...SHOWN} />)
    feed([importing])
    await screen.findByRole('option', { name: 'main' })
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(listed()).toBeNull())

    act(() => forgetFooterValues(SHOWN.draftId))

    expect(await screen.findByRole('option', { name: 'main' })).toBeTruthy()
  })

  it('opens it again when the answers went away under the open list', async () => {
    drafting('import')
    render(<NewThreadFooter {...SHOWN} />)
    feed([importing])
    await screen.findByRole('option', { name: 'main' })

    feed([], { waiting: ['git'], didNotAnswer: [] })
    expect(listed()).toBeNull()
    feed([importing])

    expect(await screen.findByRole('option', { name: 'main' })).toBeTruthy()
  })

  it.each([
    ['a new thread', 'new', {}, true],
    ['a card out of sight', 'import', {}, false],
    ['a list that already has a value', 'import', { remote: 'main', base: 'main' }, true],
  ] as const)('opens nothing by itself for %s', (_name, mode, values, visible) => {
    drafting(mode)
    Object.entries(values).forEach(([field, value]) =>
      setFooterValue(SHOWN.draftId, 'git', field, value),
    )
    render(<NewThreadFooter {...SHOWN} visible={visible} />)
    feed([importing])

    expect(listed()).toBeNull()
    expect(loads.loadChoices).not.toHaveBeenCalled()
  })

  it('opens the list once a card out of sight is shown', async () => {
    drafting('import')
    const view = render(<NewThreadFooter {...SHOWN} visible={false} />)
    feed([importing])
    expect(listed()).toBeNull()

    view.rerender(<NewThreadFooter {...SHOWN} />)

    expect(await screen.findByRole('option', { name: 'main' })).toBeTruthy()
    expect(loads.loadChoices).toHaveBeenCalledOnce()
  })

  it('shows the field a switch reveals next to it', async () => {
    const lock: SlotField = {
      id: 'lock',
      label: 'Lock',
      kind: { kind: 'toggle', value: false },
      required: false,
    }
    const reason: SlotField = { ...text('reason', 'Reason'), showIf: ['lock', 'true'] }
    render(<NewThreadFooter {...SHOWN} />)
    feed([{ ...git, fields: [lock, reason] }])

    await userEvent.click(screen.getByRole('switch', { name: 'Lock' }))

    expect(screen.getByRole('textbox', { name: 'Reason' })).toBeTruthy()
  })

  it.each([
    ['being typed as the list loads', () => {}, true],
    ['typed before the list opened', () => writeDraft('draft-1', 'fix it'), false],
  ])('leaves the keyboard in a message %s', async (_name, prepare, typesNow) => {
    let answer: (list: unknown[]) => void = () => {}
    loads.loadChoices.mockReturnValue(new Promise((resolve) => (answer = resolve)))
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

  it('draws every option in the footer itself, however narrow it is', () => {
    render(<NewThreadFooter {...SHOWN} />)
    feed([git, flow])

    expect(screen.queryByRole('button', { name: /more$/ })).toBeNull()
    expect(screen.getByRole('button', { name: 'Where' })).toBeTruthy()
    expect(screen.getByRole('textbox', { name: 'Name' })).toBeTruthy()
    expect(screen.getByRole('textbox', { name: 'Checklist' })).toBeTruthy()
  })

  const branching: SlotFooter = {
    extensionId: 'git',
    fields: [
      {
        ...where,
        label: 'Branch',
        kind: {
          kind: 'select',
          value: {
            kind: 'fixed',
            value: [
              { value: 'tree', label: 'this worktree', enabled: true },
              { value: 'new', label: 'New branch', enabled: true },
              { value: 'import', label: 'Import branch', enabled: true },
            ],
          },
        },
      },
      { ...text('name', 'Branch name'), showIf: ['where', 'new'] },
      { ...asked('remote'), label: 'Remote branch', showIf: ['where', 'import'] },
    ],
    submit: 'git.create',
  }

  function drawForking(chosen = 'tree') {
    setFooterValue(SHOWN.draftId, 'git', 'where', chosen)
    render(<textarea aria-label="Message" />)
    const message = screen.getByRole('textbox', { name: 'Message' })
    render(<NewThreadFooter {...SHOWN} onSettled={() => message.focus()} />)
    feed([branching])
    return message
  }
  const choose = async (label: string) => {
    await userEvent.click(screen.getByRole('button', { name: 'Branch' }))
    await userEvent.click(screen.getByRole('option', { name: label }))
  }

  it('puts the keyboard in the field a choice opens', async () => {
    drawForking()

    await choose('New branch')

    expect(screen.getByRole('textbox', { name: 'Branch name' })).toHaveFocus()
  })

  it('opens the list a choice reveals, ready to be searched', async () => {
    drawForking()

    await choose('Import branch')

    const search = await screen.findByRole('textbox', { name: 'Search Remote branch' })
    await waitFor(() => expect(search).toHaveFocus())
  })

  it('gives the keyboard back to the message after a choice that opens nothing', async () => {
    const message = drawForking('new')

    await choose('this worktree')

    expect(message).toHaveFocus()
  })

  it('treats the option already chosen like a fresh choice', async () => {
    drawForking('new')

    await choose('New branch')

    expect(screen.getByRole('textbox', { name: 'Branch name' })).toHaveFocus()
  })

  it('focuses, without opening, the list the choice had revealed on Escape', async () => {
    drawForking('import')
    await userEvent.click(screen.getByRole('button', { name: 'Branch' }))

    await userEvent.keyboard('{Escape}')

    expect(screen.getByRole('button', { name: 'Remote branch' })).toHaveFocus()
    expect(screen.getByRole('button', { name: 'Remote branch' })).toHaveAttribute(
      'aria-expanded',
      'false',
    )
  })

  it.each([
    ['the message when nothing is open', 'tree', 'Message'],
    ['the field the choice had opened', 'new', 'Branch name'],
  ])('hands the keyboard on Escape to %s', async (_name, chosen, target) => {
    drawForking(chosen)
    await userEvent.click(screen.getByRole('button', { name: 'Branch' }))

    await userEvent.keyboard('{Escape}')

    expect(screen.getByRole('textbox', { name: target })).toHaveFocus()
  })
})
