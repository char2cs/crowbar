import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ComposerStashPicker } from '@/features/agent/composer/draft/stash/composer-stash-picker'
import type { PromptStash } from '@/features/agent/composer/draft/stash/prompt-stash'

const stash = (patch: Partial<PromptStash>): PromptStash => ({
  id: 's1',
  markdown: 'fix the parser',
  createdAt: '2026-01-02T03:04:05.000Z',
  ...patch,
})

function draw(items: PromptStash[]) {
  const onSelect = vi.fn()
  const onClose = vi.fn()
  render(
    <ComposerStashPicker
      items={items}
      onSelect={onSelect}
      onClose={onClose}
      onFocusLost={() => {}}
    />,
  )
  return { onSelect, onClose }
}

describe('ComposerStashPicker', () => {
  it.each([
    ['its first line', 'fix the parser\nthen test', 'fix the parser'],
    ['without heading marks', '## Plan the work', 'Plan the work'],
    ['skipping blank lines', '\n  \n  hello', 'hello'],
    ['cut at 96 characters', 'x'.repeat(120), 'x'.repeat(96)],
    ['a placeholder for nothing', ' \n ', 'Untitled draft'],
  ])('summarises a stash by %s', (_, markdown, summary) => {
    draw([stash({ markdown })])

    expect(screen.getByRole('menuitem', { name: new RegExp(summary) })).toBeInTheDocument()
  })

  it('labels an unreadable date as a saved draft', () => {
    draw([stash({ createdAt: 'never' })])

    expect(screen.getByText('Saved draft')).toBeInTheDocument()
  })

  it('focuses the first entry on open', () => {
    draw([stash({ id: 'a', markdown: 'one' }), stash({ id: 'b', markdown: 'two' })])

    expect(screen.getAllByRole('menuitem')[0]).toHaveFocus()
  })

  it('leaves a keyboard the reader moved away when only the composer redraws', () => {
    const items = [stash({})]
    const picker = () => (
      <ComposerStashPicker
        items={items}
        onSelect={() => {}}
        onClose={() => {}}
        onFocusLost={() => {}}
      />
    )
    const view = render(picker())
    screen.getByRole('menuitem').blur()

    view.rerender(picker())

    expect(document.body).toHaveFocus()
  })

  it('selects the clicked entry', async () => {
    const second = stash({ id: 'b', markdown: 'two' })
    const { onSelect } = draw([stash({ id: 'a', markdown: 'one' }), second])

    await userEvent.setup().click(screen.getByRole('menuitem', { name: /two/ }))

    expect(onSelect).toHaveBeenCalledWith(second)
  })

  it.each([
    ['Escape', 1],
    ['a', 0],
  ])('closes on %s %i times', async (key, closes) => {
    const { onClose } = draw([stash({})])

    await userEvent.setup().keyboard(key === 'Escape' ? '{Escape}' : key)

    expect(onClose).toHaveBeenCalledTimes(closes)
  })
})
