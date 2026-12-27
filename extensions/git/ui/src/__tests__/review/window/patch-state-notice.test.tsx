import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { PatchStateNotice } from '@/review/window/patch-state-notice'

describe('PatchStateNotice', () => {
  it.each([
    { name: 'a loaded diff', state: undefined, said: '', retries: 0 },
    { name: 'a loading diff', state: 'loading', said: 'Loading…', retries: 0 },
    { name: 'a failed diff', state: 'failed', said: /^Could not load this diff/, retries: 1 },
  ] as const)('says what is the matter with $name', ({ state, said, retries }) => {
    const onRetry = vi.fn()
    const { container } = render(<PatchStateNotice state={state} onRetry={onRetry} />)

    screen.queryAllByRole('button', { name: 'Retry' }).forEach((button) => fireEvent.click(button))

    expect(container.textContent).toMatch(said || /^$/)
    expect(onRetry).toHaveBeenCalledTimes(retries)
  })
})
