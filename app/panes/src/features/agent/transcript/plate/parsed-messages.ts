import { createContext } from 'react'
import type { Value } from 'platejs'
import { chatMarkdownToReading } from '@/features/agent/composer/plate/shape/chat-composer-serialization'

export function createParsedMessages() {
  const parsed = new Map<string, Value>()
  function read(md: string, grammarsReady: number): Value {
    const key = `${grammarsReady}:${md}`
    const value = parsed.get(key) ?? chatMarkdownToReading(md)
    parsed.set(key, value)
    return structuredClone(value)
  }
  return { read }
}

export const ParsedMessagesContext = createContext<ReturnType<typeof createParsedMessages> | null>(
  null,
)
