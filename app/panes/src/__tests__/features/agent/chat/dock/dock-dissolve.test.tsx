import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DockDissolve } from '@/features/agent/chat/dock/dock-dissolve'

describe('DockDissolve', () => {
  it('draws the seven blur layers hidden from assistive tech', () => {
    const { container } = render(<DockDissolve />)
    expect(container.querySelector('.dissolve')?.getAttribute('aria-hidden')).toBe('true')
    expect(container.querySelectorAll('.dissolve-layer')).toHaveLength(7)
  })
})
