import { fireEvent, render, screen } from '@testing-library/react'
import { useRef } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { useDismiss } from '@/review/overlay/use-dismiss'

function Harness({ active, onDismiss }: { active: boolean; onDismiss(): void }) {
  const rootRef = useRef<HTMLDivElement>(null)
  const floatingRef = useRef<HTMLDivElement>(null)
  useDismiss(rootRef, { active, onDismiss, floatingRef })
  return (
    <div>
      <div ref={rootRef}>inside</div>
      <div ref={floatingRef}>floating</div>
      <span>outside</span>
    </div>
  )
}

describe('useDismiss', () => {
  it.each([
    { cause: 'a press outside', act: () => fireEvent.pointerDown(screen.getByText('outside')) },
    { cause: 'Escape', act: () => fireEvent.keyDown(document, { key: 'Escape' }) },
    { cause: 'a scroll', act: () => fireEvent.scroll(screen.getByText('outside')) },
  ])('dismisses on $cause only while active', ({ act }) => {
    const onDismiss = vi.fn()
    const { rerender } = render(<Harness active onDismiss={onDismiss} />)

    act()
    rerender(<Harness active={false} onDismiss={onDismiss} />)
    act()

    expect(onDismiss).toHaveBeenCalledTimes(1)
  })

  it.each(['inside', 'floating'])('ignores a press on what is %s', (part) => {
    const onDismiss = vi.fn()
    render(<Harness active onDismiss={onDismiss} />)

    fireEvent.pointerDown(screen.getByText(part))

    expect(onDismiss).not.toHaveBeenCalled()
  })
})
