import { describe, expect, it } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'

describe('TableElement', () => {
  it.each([
    [false, 3],
    [true, 2],
  ])('with readOnly=%s lays out %i columns', (readOnly, columns) => {
    const { container } = renderTable({ readOnly })

    expect(container.querySelectorAll('colgroup > col')).toHaveLength(columns)
  })

  it('gives every column the default width as a CSS variable', () => {
    const { container } = renderTable({ readOnly: true })
    const wrapper = container.querySelector('table')?.parentElement

    expect(wrapper?.style.getPropertyValue('--table-col-0')).toBe('120px')
    expect(wrapper?.style.getPropertyValue('--table-col-1')).toBe('120px')
  })

  it('reserves room for the control column only when editable', () => {
    const editable = renderTable().container.querySelector('table')
    const readOnly = renderTable({ readOnly: true }).container.querySelector('table')

    expect(editable?.style.width).toBe('248px')
    expect(readOnly?.style.width).toBe('240px')
  })

  it('renders the body rows inside the table', () => {
    const { container } = renderTable({ readOnly: true })

    expect(container.querySelectorAll('table > tbody > tr')).toHaveLength(2)
  })
})
