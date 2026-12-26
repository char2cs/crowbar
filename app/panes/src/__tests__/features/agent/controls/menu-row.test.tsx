import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MenuRow } from '@/features/agent/controls/menu-row'

describe('MenuRow', () => {
  it.each([
    ['ticked', true, false, 1, 1],
    ['unticked', false, false, 0, 1],
    ['disabled', false, true, 0, 0],
  ])('draws a row that is %s', (_name, ticked, disabled, ticks, picks) => {
    const onClick = vi.fn()
    render(
      <MenuRow ticked={ticked} highlighted={false} disabled={disabled} onClick={onClick}>
        Alpha
      </MenuRow>,
    )
    const row = screen.getByRole('button', { name: 'Alpha' })

    fireEvent.click(row)

    expect(row.querySelectorAll('svg')).toHaveLength(ticks)
    expect(onClick).toHaveBeenCalledTimes(picks)
  })
})
