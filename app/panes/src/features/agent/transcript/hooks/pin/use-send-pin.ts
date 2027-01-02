import { useEffectEvent, useLayoutEffect, useState } from 'react'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { SendWatch } from '@/features/agent/transcript/lib/notice/send-watch'
import { isPhone } from '@/lib/shell/platform'

interface SendPinQuery {
  chatId: string
  pinnedId: string | null
  setPinnedId: (id: string) => void
  working: boolean
  landed: (id: string) => boolean
  stick: () => void
}

export function useSendPin(query: SendPinQuery): void {
  const { chatId, pinnedId, setPinnedId, working, landed, stick } = query
  const sent = useChatStore((s) => s.sending[chatId]?.at(-1)?.requestId)
  const queued = useChatStore((s) => s.feeds[chatId]?.facts.queue.at(-1)?.requestId)
  const [watch] = useState(() => new SendWatch())
  const newest = sent ?? queued ?? null
  const sending = sent !== undefined
  const onChange = useEffectEvent(() => {
    const id = watch.pinFor({ newest, sending, working, landed })
    const pinnable = !!id && !isPhone() && id !== pinnedId
    if (!pinnable || !id) return
    stick()
    setPinnedId(id)
  })
  useLayoutEffect(() => onChange(), [newest, sending])
}
