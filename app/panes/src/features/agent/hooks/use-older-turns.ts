import { type RefObject, useEffect, useLayoutEffect, useRef } from 'react'
import { nearsLoadedTop } from '@/features/agent/lib/feed-window'
import { loadOlder } from '@/features/agent/stores/feed/chat-feed'
import { useChatStore } from '@/features/agent/stores/chat-store'

const restEvent = () => ('onscrollend' in window ? 'scrollend' : 'scroll')

function loadNearTop(el: HTMLElement, chatId: string) {
  if (nearsLoadedTop(el.scrollTop, el.clientHeight)) void loadOlder(chatId)
}

function followTop(el: HTMLElement, load: () => void) {
  const settled = restEvent()
  el.addEventListener(settled, load)
  return () => el.removeEventListener(settled, load)
}

export function useOlderTurns(
  chatId: string,
  scrollRef: RefObject<HTMLElement | null>,
  keepPlace: () => void,
) {
  const shownFrom = useRef<{ chatId: string; from: number } | null>(null)
  const from = useChatStore((s) => s.feeds[chatId]?.from ?? 0)
  useLayoutEffect(() => keepPlace(), [from, keepPlace])
  useEffect(() => {
    const el = scrollRef.current
    const before = shownFrom.current
    shownFrom.current = { chatId, from }
    if (from === 0 || !el) return
    const load = () => loadNearTop(el, chatId)
    const grew = before?.chatId === chatId && from < before.from
    if (grew || el.scrollHeight <= el.clientHeight) load()
    return followTop(el, load)
  }, [chatId, from, scrollRef])
}
