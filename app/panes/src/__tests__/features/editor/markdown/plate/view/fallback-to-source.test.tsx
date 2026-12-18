import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FallbackToSource } from '@/features/editor/markdown/plate/view/fallback-to-source'

describe('FallbackToSource', () => {
  it('announces the switch and runs the fallback once on mount', () => {
    const onMount = vi.fn()

    render(<FallbackToSource onMount={onMount} />)

    expect(screen.getByText(/switching to source view/i)).toBeInTheDocument()
    expect(onMount).toHaveBeenCalledTimes(1)
  })
})
