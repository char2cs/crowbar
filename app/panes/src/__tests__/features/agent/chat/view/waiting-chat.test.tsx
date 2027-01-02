import { render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { WaitingChat } from '@/features/agent/chat/view/waiting-chat'

beforeEach(() => setDevice('phone'))
afterEach(() => void vi.restoreAllMocks())

describe('WaitingChat', () => {
  it('draws an empty message box that takes no text and no focus', () => {
    const { container } = render(<WaitingChat />)
    const box = screen.getByRole('textbox', { name: 'Message the agent' })
    expect(box.closest('[inert]')).not.toBeNull()
    expect(container.contains(document.activeElement)).toBe(false)
    expect(box.querySelector('[data-slate-string]')).toBeNull()
  })

  it('keeps the places of the low bar, with nothing to send and no agent named yet', () => {
    const { container } = render(<WaitingChat />)
    expect(screen.getByRole('tab', { name: 'Chat' }).getAttribute('aria-selected')).toBe('true')
    expect(screen.getByRole<HTMLButtonElement>('button', { name: 'Send prompt' }).disabled).toBe(
      true,
    )
    expect(container.querySelector('.underbar')?.textContent?.trim()).toBe('')
  })
})
