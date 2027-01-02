import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { TrayIconButton } from '@/features/agent/trays/row/tray-icon-button'

describe('TrayIconButton', () => {
  it.each([
    { name: 'works', disabled: false, presses: 1 },
    { name: 'rests when disabled', disabled: true, presses: 0 },
  ])('$name', ({ disabled, presses }) => {
    const onClick = vi.fn()
    render(
      <TrayIconButton tip="Edit" label="Edit it" disabled={disabled} onClick={onClick}>
        <i />
      </TrayIconButton>,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Edit it' }))
    expect(onClick).toHaveBeenCalledTimes(presses)
  })
})
