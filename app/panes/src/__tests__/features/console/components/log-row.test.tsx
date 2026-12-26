import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { LogRow } from '@/features/console/components/log-row'
import type { LogRecord } from '@/features/console/lib/record/log-record'

const record: LogRecord = {
  seq: 7,
  iso: '2026-10-04T14:02:14.390Z',
  level: 'warn',
  component: 'release',
  msg: 'channel lookup slow',
  fields: [{ key: 'took', kind: 'duration', value: '1.8s' }],
}

describe('LogRow', () => {
  it('shows the level, message and fields of the record', () => {
    render(<LogRow id={7} record={record} expanded={false} onToggle={() => {}} />)
    expect(screen.getByText('WARN')).toBeTruthy()
    expect(screen.getByText('channel lookup slow')).toBeTruthy()
    expect(screen.getByText('took')).toBeTruthy()
    expect(screen.getByText('1.8s')).toBeTruthy()
  })

  it('reports its id when clicked', () => {
    const onToggle = vi.fn()
    render(<LogRow id={7} record={record} expanded={false} onToggle={onToggle} />)
    fireEvent.click(screen.getByRole('button'))
    expect(onToggle).toHaveBeenCalledWith(7)
  })

  it.each([
    [false, 'false', 0],
    [true, 'true', 1],
  ])('expanded=%s sets aria-expanded and the json view', (expanded, aria, jsonViews) => {
    const { container } = render(
      <LogRow id={7} record={record} expanded={expanded} onToggle={() => {}} />,
    )
    expect(screen.getByRole('button').getAttribute('aria-expanded')).toBe(aria)
    expect(container.querySelectorAll('[data-slot="log-json"]')).toHaveLength(jsonViews)
  })
})
