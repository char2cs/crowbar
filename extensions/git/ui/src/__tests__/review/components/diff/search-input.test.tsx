import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SearchInput } from '@/review/components/diff/search-input'

function renderInput(withClose = true) {
  const handlers = {
    onQueryChange: vi.fn(),
    onMove: vi.fn(),
    onClose: withClose ? vi.fn() : undefined,
  }
  render(<SearchInput query="foo" {...handlers} />)
  return { ...handlers, input: screen.getByRole('searchbox', { name: 'Find in diff' }) }
}

describe('SearchInput', () => {
  it('shows the query and reports edits', () => {
    const { input, onQueryChange } = renderInput()

    fireEvent.change(input, { target: { value: 'foobar' } })

    expect((input as HTMLInputElement).value).toBe('foo')
    expect(onQueryChange).toHaveBeenCalledWith('foobar')
  })

  it.each([
    { init: { key: 'Enter' }, step: 1 },
    { init: { key: 'Enter', shiftKey: true }, step: -1 },
  ])('moves $step on $init', ({ init, step }) => {
    const { input, onMove } = renderInput()

    fireEvent.keyDown(input, init)

    expect(onMove).toHaveBeenCalledWith(step)
  })

  it.each([
    { closable: true, closes: 1 },
    { closable: false, closes: 0 },
  ])('with closable=$closable Escape closes $closes times', ({ closable, closes }) => {
    const { input, onClose, onMove } = renderInput(closable)

    fireEvent.keyDown(input, { key: 'Escape' })

    expect(onClose?.mock.calls.length ?? 0).toBe(closes)
    expect(onMove).not.toHaveBeenCalled()
  })
})
