import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { SettingActionButton } from '@/features/settings/components/tabs/control/setting-action-button'

describe('SettingActionButton', () => {
  it('runs its action when pressed', async () => {
    const onClick = vi.fn()
    render(<SettingActionButton onClick={onClick}>Export</SettingActionButton>)

    await userEvent.click(screen.getByRole('button', { name: 'Export' }))

    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('does nothing while disabled', async () => {
    const onClick = vi.fn()
    render(
      <SettingActionButton disabled onClick={onClick}>
        Export
      </SettingActionButton>,
    )

    await userEvent.click(screen.getByRole('button', { name: 'Export' }))

    expect(onClick).not.toHaveBeenCalled()
  })

  it.each([
    ['its aria label when one is given', 'Export all', 'Export all'],
    ['its text otherwise', undefined, 'Export'],
  ])('is named by %s', (_name, ariaLabel, name) => {
    render(
      <SettingActionButton ariaLabel={ariaLabel} onClick={vi.fn()}>
        Export
      </SettingActionButton>,
    )

    expect(screen.getByRole('button', { name })).toBeInTheDocument()
  })
})
