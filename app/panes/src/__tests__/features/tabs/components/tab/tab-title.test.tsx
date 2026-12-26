import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { TabTitle } from '@/features/tabs/components/tab/tab-title'

describe('TabTitle', () => {
  it.each([
    ['an active tab', true, false],
    ['an inactive tab', false, false],
    ['a preview tab', true, true],
  ])('renders the display name of %s', (_name, isActive, isPreview) => {
    render(<TabTitle displayName="bar.ts" isActive={isActive} isPreview={isPreview} />)
    expect(screen.getByText('bar.ts')).toBeInTheDocument()
  })
})
