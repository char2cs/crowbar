import { createContext } from 'react'

export const ChatHeaderSlotContext = createContext<{
  element: HTMLElement | null
  setElement(element: HTMLElement | null): void
} | null>(null)
