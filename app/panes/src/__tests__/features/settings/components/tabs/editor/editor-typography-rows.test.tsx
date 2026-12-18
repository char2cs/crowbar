import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { EditorTypographyRows } from '@/features/settings/components/tabs/editor/editor-typography-rows'

afterEach(cleanup)

describe('EditorTypographyRows', () => {
  it('lists its settings', () => {
    render(<EditorTypographyRows />)
    expect(screen.getByText('Editor Font Family')).toBeInTheDocument()
  })
})
