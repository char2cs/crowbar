import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { EditorViewRows } from '@/features/settings/components/tabs/editor/editor-view-rows'

afterEach(cleanup)

describe('EditorViewRows', () => {
  it('lists its settings', () => {
    render(<EditorViewRows />)
    expect(screen.getByText('Indent Guides')).toBeInTheDocument()
  })
})
