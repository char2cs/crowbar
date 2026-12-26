import { describe, expect, it } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'

describe('TableCellHeaderElement', () => {
  it('renders header cells as th and body cells as td', () => {
    const { container } = renderTable({ readOnly: true })

    expect([...container.querySelectorAll('th')].map((cell) => cell.textContent)).toEqual([
      'A',
      'B',
    ])
    expect([...container.querySelectorAll('td')].map((cell) => cell.textContent)).toEqual([
      'C',
      'D',
    ])
  })
})
