import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { EditorBehaviourRows } from '@/features/settings/components/tabs/editor/editor-behaviour-rows'

afterEach(cleanup)

describe('EditorBehaviourRows', () => {
  it('lists its settings', () => {
    render(<EditorBehaviourRows />)
    expect(screen.getByText('Parameter Hints')).toBeInTheDocument()
  })
})
