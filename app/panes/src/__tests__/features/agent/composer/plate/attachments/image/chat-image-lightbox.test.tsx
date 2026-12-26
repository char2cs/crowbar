import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChatImageLightbox } from '@/features/agent/composer/plate/attachments/image/chat-image-lightbox'

describe('ChatImageLightbox', () => {
  it('keeps its own swipes over the whole screen it covers', () => {
    render(<ChatImageLightbox src="a.png" alt="diagram" open onOpenChange={vi.fn()} />)
    const keeper = screen.getByRole('img', { name: 'diagram' }).closest('[data-swipe="keep"]')
    expect(keeper).toHaveAttribute('data-slot', 'dialog-viewport')
  })
})
