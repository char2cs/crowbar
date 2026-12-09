import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SegmentedTabs } from '@/review/components/controls/segmented-tabs'

const ITEMS = [
  { value: 'conversation', label: 'Conversation', badge: <span>2</span> },
  { value: 'files', label: 'Files changed' },
] as const

function renderTabs(value: 'conversation' | 'files') {
  const onChange = vi.fn()
  render(<SegmentedTabs label="Review view" value={value} items={ITEMS} onChange={onChange} />)
  return onChange
}

describe('SegmentedTabs', () => {
  it('marks the current value as the selected tab', () => {
    renderTabs('files')

    expect(screen.getByRole('tab', { name: 'Files changed' }).getAttribute('aria-selected')).toBe(
      'true',
    )
    expect(screen.getByRole('tab', { name: /Conversation/ }).getAttribute('aria-selected')).toBe(
      'false',
    )
  })

  it('reports the clicked tab', () => {
    const onChange = renderTabs('conversation')

    fireEvent.click(screen.getByRole('tab', { name: 'Files changed' }))

    expect(onChange).toHaveBeenCalledWith('files')
  })

  it.each([
    { from: 'Files changed', key: 'ArrowRight', to: 'conversation' },
    { from: 'Files changed', key: 'ArrowLeft', to: 'conversation' },
    { from: 'Conversation2', key: 'ArrowRight', to: 'files' },
  ])('moves from $from to $to on $key and wraps around', ({ from, key, to }) => {
    const onChange = renderTabs('files')

    fireEvent.keyDown(screen.getByRole('tab', { name: from }), { key })

    expect(onChange).toHaveBeenCalledWith(to)
  })
})
