import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ScrollFrame } from '@/features/agent/transcript/scroll-frame'

const anchor = {
  scrollRef: { current: null },
  onScroll: vi.fn(),
  intent: {},
} as never

describe('ScrollFrame', () => {
  it.each([
    { name: 'no floor', floor: 0, released: false, minHeight: '', pin: null },
    { name: 'a floor', floor: 300, released: false, minHeight: '300px', pin: null },
    { name: 'a released pin', floor: 300, released: true, minHeight: '300px', pin: 'released' },
  ])('draws the stream with $name', ({ floor, released, minHeight, pin }) => {
    const { container } = render(
      <ScrollFrame anchor={anchor} floor={floor} released={released}>
        <p>rows</p>
      </ScrollFrame>,
    )
    const stream = container.querySelector<HTMLElement>('.stream')!
    expect(screen.getByTestId('agent-message-list')).toContainElement(stream)
    expect(stream.style.minHeight).toBe(minHeight)
    expect(stream.getAttribute('data-pin')).toBe(pin)
    expect(screen.getByText('rows')).toBeInTheDocument()
  })
})
