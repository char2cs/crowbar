import { fireEvent, render, screen } from '@testing-library/react'
import { useRef } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { useDismiss } from '@/review/components/controls/use-dismiss'

function Harness({ active, onDismiss }: { active: boolean; onDismiss(): void }) {
  const rootRef = useRef<HTMLDivElement>(null)
  useDismiss(rootRef, { active, onDismiss })
  return (
    <div>
      <div ref={rootRef}>inside</div>
      <span>outside</span>
    </div>
  )
}

describe('useDismiss', () => {
  it('dismisses on a press outside the element and on Escape', () => {
    const onDismiss = vi.fn()
    render(<Harness active onDismiss={onDismiss} />)

    fireEvent.pointerDown(screen.getByText('outside'))
    fireEvent.keyDown(document, { key: 'Escape' })

    expect(onDismiss).toHaveBeenCalledTimes(2)
  })

  it('ignores a press inside the element and anything while inactive', () => {
    const onDismiss = vi.fn()
    const { rerender } = render(<Harness active onDismiss={onDismiss} />)

    fireEvent.pointerDown(screen.getByText('inside'))
    rerender(<Harness active={false} onDismiss={onDismiss} />)
    fireEvent.pointerDown(screen.getByText('outside'))
    fireEvent.keyDown(document, { key: 'Escape' })

    expect(onDismiss).not.toHaveBeenCalled()
  })
})
