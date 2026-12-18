import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { TerminalSearch } from '@/features/terminal/components/search/terminal-search'

function props(overrides: Partial<Parameters<typeof TerminalSearch>[0]> = {}) {
  return {
    isVisible: true,
    onSearch: vi.fn(),
    onNext: vi.fn(),
    onPrevious: vi.fn(),
    onClose: vi.fn(),
    currentMatch: 0,
    totalMatches: 0,
    ...overrides,
  }
}

const field = () => screen.getByPlaceholderText('Find in terminal...')

describe('TerminalSearch', () => {
  it('renders nothing while hidden', () => {
    const { container } = render(<TerminalSearch {...props({ isVisible: false })} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('searches as the term is typed', () => {
    const p = props()
    render(<TerminalSearch {...p} />)
    fireEvent.change(field(), { target: { value: 'needle' } })
    expect(p.onSearch).toHaveBeenCalledWith('needle', {
      caseSensitive: false,
      wholeWord: false,
      regex: false,
    })
  })

  it.each([
    ['Enter', {}, 'onNext'],
    ['Enter', { shiftKey: true }, 'onPrevious'],
  ] as const)('%s with %j steps with %s', (key, init, callback) => {
    const p = props()
    render(<TerminalSearch {...p} />)
    fireEvent.change(field(), { target: { value: 'needle' } })
    fireEvent.keyDown(field(), { key, ...init })
    expect(p[callback]).toHaveBeenCalledOnce()
  })

  it('does not step with nothing typed, and closes on Escape', () => {
    const p = props()
    render(<TerminalSearch {...p} />)
    fireEvent.keyDown(field(), { key: 'Enter' })
    expect(p.onNext).not.toHaveBeenCalled()
    fireEvent.keyDown(field(), { key: 'Escape' })
    expect(p.onClose).toHaveBeenCalledOnce()
  })
})
