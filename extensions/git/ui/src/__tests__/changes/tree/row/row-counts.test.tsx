import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { RowCounts } from '@/changes/tree/row/row-counts'

describe('RowCounts', () => {
  it.each([
    [3, 1, '+3-1'],
    [3, 0, '+3'],
    [0, 2, '-2'],
    [0, 0, ''],
    [-1, -1, ''],
  ])('%i added and %i deleted read %j', (added, deleted, text) => {
    const { container } = render(<RowCounts added={added} deleted={deleted} compact={false} />)
    expect(container.textContent).toBe(text)
  })
})
