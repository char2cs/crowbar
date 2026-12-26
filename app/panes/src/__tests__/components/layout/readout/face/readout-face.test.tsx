import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { ReadoutFace } from '@/components/layout/readout/face/readout-face'

describe('ReadoutFace', () => {
  it('shows its children as decoration hidden from assistive tech', () => {
    const { container } = render(<ReadoutFace>readout body</ReadoutFace>)
    expect(screen.getByText('readout body')).toBe(container.firstElementChild)
    expect(container.firstElementChild).toHaveAttribute('aria-hidden', 'true')
  })
})
