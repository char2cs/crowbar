import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FirstSpace } from '@/components/layout/first-space'

describe('FirstSpace', () => {
  it('says there are no spaces, and what a space is for', () => {
    render(<FirstSpace />)
    expect(screen.getByRole('heading', { name: 'No spaces yet.' })).toBeInTheDocument()
    expect(screen.getByText('A space is the place where your repositories live.')).toBeTruthy()
  })
})
