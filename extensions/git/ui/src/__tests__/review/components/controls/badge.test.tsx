import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Badge } from '@/review/components/controls/badge'

describe('Badge', () => {
  it('renders its content and forwards span attributes', () => {
    render(<Badge title="open threads">3</Badge>)

    expect(screen.getByTitle('open threads').textContent).toBe('3')
  })
})
