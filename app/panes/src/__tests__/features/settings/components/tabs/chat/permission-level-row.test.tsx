import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { PermissionLevelRow } from '@/features/settings/components/tabs/chat/permission-level-row'

describe('PermissionLevelRow', () => {
  it('shows the current level', () => {
    render(<PermissionLevelRow level="guarded" onChange={vi.fn()} />)

    expect(screen.getByTestId('default-permission-level-trigger')).toHaveTextContent(/guarded/i)
  })

  it('reports the level the user picks', async () => {
    const onChange = vi.fn()
    render(<PermissionLevelRow level="guarded" onChange={onChange} />)

    await userEvent.click(screen.getByTestId('default-permission-level-trigger'))
    await userEvent.click(await screen.findByTestId('default-permission-level-option-trusted'))

    expect(onChange).toHaveBeenCalledWith('trusted', expect.anything())
  })
})
