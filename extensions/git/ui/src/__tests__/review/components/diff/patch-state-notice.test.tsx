import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { PatchStateNotice } from '@/review/components/diff/patch-state-notice'
import type { PatchState } from '@/review/components/diff/patch-state'

function renderNotice(state: PatchState | undefined) {
  const onExpand = vi.fn()
  const onRetry = vi.fn()
  const view = render(
    <PatchStateNotice path="a.ts" state={state} onExpand={onExpand} onRetry={onRetry} />,
  )
  return { onExpand, onRetry, view }
}

describe('PatchStateNotice', () => {
  it('shows nothing for a loaded patch', () => {
    const { view } = renderNotice(undefined)

    expect(view.container.textContent).toBe('')
  })

  it('says it is loading', () => {
    renderNotice('loading')

    expect(screen.getByText('Loading…')).toBeTruthy()
  })

  it.each([
    { state: 'failed', text: 'Could not load this diff', button: 'Retry', reported: 'onRetry' },
    { state: 'truncated', text: 'Diff truncated', button: 'Show all', reported: 'onExpand' },
  ] as const)('on $state offers "$button"', ({ state, text, button, reported }) => {
    const handlers = renderNotice(state)

    fireEvent.click(screen.getByRole('button', { name: button }))

    expect(screen.getByText(text, { exact: false })).toBeTruthy()
    expect(handlers[reported]).toHaveBeenCalledWith('a.ts')
  })
})
