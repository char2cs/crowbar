import { useRef } from 'react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { cleanup, fireEvent, render } from '@testing-library/react'
import { usePaneActivation } from '@/features/panes/hooks/input/use-pane-activation'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

function Harness({ paneId }: { paneId: string }) {
  const ref = useRef<HTMLDivElement>(null)
  usePaneActivation(paneId, ref)
  return (
    <div ref={ref} data-testid="pane">
      <span data-testid="plain">text</span>
      <button data-testid="button">go</button>
      <textarea className="xterm-helper-textarea" data-testid="terminal" />
    </div>
  )
}

let other: string

beforeEach(() => {
  resetWindowPaneStoreForTests()
  other = windowPaneStore.getState().paneActions.splitPane(ROOT_PANE_ID, 'horizontal')!
  windowPaneStore.getState().paneActions.setActivePane(ROOT_PANE_ID)
})
afterEach(() => {
  cleanup()
  resetWindowPaneStoreForTests()
})

describe('usePaneActivation', () => {
  it.each([
    ['plain content', 'plain', 'this pane'],
    ['a terminal typing surface', 'terminal', 'this pane'],
    ['a button, which handles its own press', 'button', 'the previous pane'],
  ])('on a press in %s the active pane becomes %s', (_, testId, expectedPane) => {
    const expectedActive = expectedPane === 'this pane' ? other : ROOT_PANE_ID
    const { getByTestId } = render(<Harness paneId={other} />)

    fireEvent.mouseDown(getByTestId(testId))

    expect(windowPaneStore.getState().activePaneId).toBe(expectedActive)
  })
})
