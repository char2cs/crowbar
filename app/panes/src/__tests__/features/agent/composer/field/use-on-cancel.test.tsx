import { fireEvent, render, screen } from '@testing-library/react'
import { useRef } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { useOnCancel } from '@/features/agent/composer/field/use-on-cancel'

function Picker({ onCancel }: { onCancel: (() => void) | null }) {
  const ref = useRef<HTMLInputElement>(null)
  useOnCancel(ref, onCancel)
  return <input ref={ref} aria-label="picker" />
}

describe('useOnCancel', () => {
  it.each([
    { name: 'calls the handler when the picker is cancelled', active: true, calls: 1 },
    { name: 'ignores the cancel when no handler is given', active: false, calls: 0 },
  ])('$name', ({ active, calls }) => {
    const handler = vi.fn()
    render(<Picker onCancel={active ? handler : null} />)
    fireEvent(screen.getByLabelText('picker'), new Event('cancel'))
    expect(handler).toHaveBeenCalledTimes(calls)
  })
})
