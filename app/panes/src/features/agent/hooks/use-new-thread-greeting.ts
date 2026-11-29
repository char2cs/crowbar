import { useEffect, useRef, useState } from 'react'
import { newThreadGreeting } from '@/features/agent/chat/new-thread-greeting'

const greet = () => newThreadGreeting(new Date(), Math.random)

export function useNewThreadGreeting({ isVisible }: { isVisible: boolean }): string {
  const [greeting, setGreeting] = useState(() => (isVisible ? greet() : ''))
  const wasVisible = useRef(isVisible)
  useEffect(() => {
    if (isVisible && !wasVisible.current) setGreeting(greet())
    wasVisible.current = isVisible
  }, [isVisible])
  return greeting
}
