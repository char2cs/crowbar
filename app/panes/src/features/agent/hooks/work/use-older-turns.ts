import { type RefObject, useEffect, useLayoutEffect } from 'react'
import { nearsLoadedTop } from '@/features/agent/lib/turn/feed-window'
import { loadOlder } from '@/features/agent/stores/feed/chat-feed'
import { useChatStore } from '@/features/agent/stores/chat-store'

function followTop(el: HTMLElement, chatId: string) {
  const load = () => {
    if (nearsLoadedTop(el.scrollTop, el.clientHeight)) void loadOlder(chatId)
  }
  if (el.scrollHeight <= el.clientHeight) load()
  el.addEventListener('scrollend', load)
  return () => el.removeEventListener('scrollend', load)
}

export function useOlderTurns(
  chatId: string,
  scrollRef: RefObject<HTMLElement | null>,
  keepPlace: () => void,
) {
  const from = useChatStore((s) => s.feeds[chatId]?.from ?? 0)
  useLayoutEffect(() => keepPlace(), [from, keepPlace])
  useEffect(() => {
    const el = scrollRef.current
    if (from === 0 || !el) return
    return followTop(el, chatId)
  }, [chatId, from, scrollRef])
}
