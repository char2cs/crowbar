import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FileExplorerSearchInput } from '@/features/file-explorer/file-explorer/components/file-explorer-search-input'
import type { TreeSearch } from '@/features/file-explorer/file-explorer/hooks/use-tree-search'

function renderInput() {
  const search = {
    query: 'abc',
    setQuery: vi.fn(),
    inputRef: { current: null },
  } as unknown as TreeSearch
  const onNavigateMatch = vi.fn()
  const onClose = vi.fn()
  render(
    <FileExplorerSearchInput search={search} onNavigateMatch={onNavigateMatch} onClose={onClose} />,
  )
  return { search, onNavigateMatch, onClose, input: screen.getByLabelText('Filter files in tree') }
}

describe('FileExplorerSearchInput', () => {
  it('shows the query and reports typing', () => {
    const { input, search } = renderInput()
    expect(input).toHaveValue('abc')
    fireEvent.change(input, { target: { value: 'abcd' } })
    expect(search.setQuery).toHaveBeenCalledWith('abcd')
  })

  it.each([
    {
      name: 'Enter steps to the next match',
      key: 'Enter',
      shiftKey: false,
      step: 1,
      closes: false,
    },
    {
      name: 'Shift+Enter steps to the previous match',
      key: 'Enter',
      shiftKey: true,
      step: -1,
      closes: false,
    },
    { name: 'Escape closes the search', key: 'Escape', shiftKey: false, step: null, closes: true },
  ])('$name', ({ key, shiftKey, step, closes }) => {
    const { input, onNavigateMatch, onClose } = renderInput()
    fireEvent.keyDown(input, { key, shiftKey })
    expect(onClose).toHaveBeenCalledTimes(closes ? 1 : 0)
    expect(onNavigateMatch.mock.calls).toEqual(step === null ? [] : [[step]])
  })

  it('leaves other keys alone', () => {
    const { input, onNavigateMatch, onClose } = renderInput()
    fireEvent.keyDown(input, { key: 'a' })
    expect(onNavigateMatch).not.toHaveBeenCalled()
    expect(onClose).not.toHaveBeenCalled()
  })
})
