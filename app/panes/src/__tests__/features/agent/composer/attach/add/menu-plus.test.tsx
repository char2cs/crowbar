import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { MenuPlus } from '@/features/agent/composer/attach/add/menu-plus'

const item = { id: 'one', label: 'One', icon: <i />, glyph: 'At', run: vi.fn() }
const plus = () => screen.getByRole('button', { name: 'Add to this message' })

describe('MenuPlus', () => {
  it('runs the item picked from its menu', async () => {
    render(<MenuPlus items={[item]} />)
    await userEvent.click(plus())
    await userEvent.click(await screen.findByRole('menuitem', { name: 'One' }))
    expect(item.run).toHaveBeenCalledOnce()
  })

  it('opens nothing while disabled', () => {
    render(<MenuPlus items={[item]} disabled />)
    expect(plus()).toBeDisabled()
  })
})
