import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/new-thread-footer.test.tsx
import { chatSession } from '@/entries/chat-pane/chat-session'
import { NewThreadFooter } from '@/features/agent/composer/new-thread-footer/new-thread-footer'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  footerEntries,
  useFooterValues,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'
=======
import { chatSession } from '@/entries/chat-pane/chat-session'
import { NewThreadFooter } from '@/features/agent/composer/new-thread-footer/new-thread-footer'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import {
  footerEntries,
  useFooterValues,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/new-thread-footer/new-thread-footer.test.tsx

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
  retry.mockReset()
  sizeRow(500, 60)
  useFooterValues.setState({}, true)
  chatSession.setState({ chatId: 'draft-1' })
})
afterEach(() => vi.restoreAllMocks())

describe('NewThreadFooter', () => {
  it('draws each contributor’s fields as chips, the owner first, with the defaults chosen', () => {
    render(<NewThreadFooter />)
    feed([git, flow])
    expect(screen.getByRole('button', { name: 'Where' }).textContent).toBe('this worktree')
    const names = screen.getAllByRole('textbox').map((box) => box.getAttribute('aria-label'))
    expect(names).toEqual(['Name', 'Checklist'])
  })

  it('keeps what is typed for the draft, to travel with it at Send', () => {
    render(<NewThreadFooter />)
    feed([git])
    fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'feat/x' } })
    expect(footerEntries('draft-1')).toEqual([
      { ext: 'git', submit: 'git.create', values: { where: 'tree', name: 'feat/x' } },
    ])
  })

  it('shows a skeleton for a contributor that has not answered, and fills in when it does', () => {
    render(<NewThreadFooter />)
    feed([], { waiting: ['git'], didNotAnswer: [] })
    expect(screen.getAllByLabelText('Loading options')).toHaveLength(1)
    feed([git])
    expect(screen.queryByLabelText('Loading options')).toBeNull()
    expect(screen.getByRole('button', { name: 'Where' })).toBeTruthy()
  })

  it('says which extension did not answer and offers a retry', async () => {
    render(<NewThreadFooter />)
    feed([], { waiting: [], didNotAnswer: [{ extensionId: 'git', name: 'Git' }] })
    expect(screen.getByRole('status').textContent).toContain('Git didn’t answer')
    await userEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(retry).toHaveBeenCalledOnce()
  })

  it.each([
    ['collapses the chips that do not fit under +N', 100, 2],
    ['has no overflow chip when everything fits', 500, 0],
  ])('%s', async (_name, width, hidden) => {
    sizeRow(width, 60)
    render(<NewThreadFooter />)
    feed([git, flow])
    expect(screen.queryAllByRole('button', { name: /more$/ })).toHaveLength(hidden ? 1 : 0)
    if (!hidden) return
    await userEvent.click(screen.getByRole('button', { name: `${hidden} more` }))
    expect(await screen.findAllByRole('textbox', { name: 'Checklist' })).not.toHaveLength(0)
  })
})
