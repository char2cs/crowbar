import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MobileFilesSearch } from '@/features/window/components/mobile/mobile-files-search'

describe('MobileFilesSearch', () => {
  it('reports what is typed', () => {
    const onQueryChange = vi.fn()
    render(<MobileFilesSearch query="" onQueryChange={onQueryChange} />)
    fireEvent.change(screen.getByRole('searchbox', { name: 'Search files' }), {
      target: { value: 'pric' },
    })
    expect(onQueryChange).toHaveBeenCalledWith('pric')
  })

  it.each([
    { name: 'offers no clear button for an empty query', query: '', clear: false },
    { name: 'offers a clear button once something is typed', query: 'x', clear: true },
  ])('$name', ({ query, clear }) => {
    render(<MobileFilesSearch query={query} onQueryChange={vi.fn()} />)
    expect(screen.queryByRole('button', { name: 'Clear search' }) !== null).toBe(clear)
  })

  it('clears the query', () => {
    const onQueryChange = vi.fn()
    render(<MobileFilesSearch query="x" onQueryChange={onQueryChange} />)
    fireEvent.click(screen.getByRole('button', { name: 'Clear search' }))
    expect(onQueryChange).toHaveBeenCalledWith('')
  })
})
