import { useEffect } from 'react'
import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  ChatHeaderSlot,
  useChatHeaderSlotElement,
} from '@/features/agent/hooks/pane/chat-header-slot'
import { ChatHeaderSlotProvider } from '@/features/agent/hooks/pane/chat-header-slot-provider'

function Portaled({ onElement }: { onElement(element: HTMLElement | null): void }) {
  const element = useChatHeaderSlotElement()
  useEffect(() => {
    onElement(element)
  }, [element, onElement])
  return null
}

function Harness({ provided, seen }: { provided: boolean; seen: (HTMLElement | null)[] }) {
  const body = (
    <>
      <ChatHeaderSlot />
      <Portaled onElement={(element) => seen.push(element)} />
    </>
  )
  return provided ? <ChatHeaderSlotProvider>{body}</ChatHeaderSlotProvider> : body
}

describe('ChatHeaderSlot', () => {
  it.each([
    ['hands the rendered slot element to hooks under the same provider', true],
    ['has no slot element without a provider', false],
  ])('%s', (_name, provided) => {
    const seen: (HTMLElement | null)[] = []
    const { container } = render(<Harness provided={provided} seen={seen} />)
    expect(seen.at(-1)).toBe(provided ? container.firstElementChild : null)
  })

  it('renders an empty container to portal into', () => {
    const { container } = render(<ChatHeaderSlot />)
    expect(container.firstElementChild?.childElementCount).toBe(0)
  })
})
