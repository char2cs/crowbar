import { useEffectEvent, useLayoutEffect, useState } from 'react'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { NO_OUTBOX } from '@/features/agent/transcript/hooks/use-transcript-rows'
<<<<<<< HEAD:app/panes/src/features/agent/transcript/hooks/use-outbox-pin.ts
import { OutboxWatch } from '@/features/agent/transcript/lib/notice/outbox-watch'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import { OutboxWatch } from '@/features/agent/transcript/lib/notice/outbox-watch'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/hooks/pin/use-outbox-pin.ts

interface OutboxPinQuery {
  chatId: string
  pinnedId: string | null
  setPinnedId: (id: string) => void
  working: boolean
  landed: (id: string) => boolean
  stick: () => void
}

export function useOutboxPin(query: OutboxPinQuery): void {
  const { chatId, pinnedId, setPinnedId, working, landed, stick } = query
  const outbox = useChatStore((s) => s.outbox[chatId] ?? NO_OUTBOX)
  const [watch] = useState(() => new OutboxWatch())
  const newest = outbox.at(-1)?.requestId ?? null
  const sending = outbox.at(-1)?.state === 'sending'
  const onChange = useEffectEvent(() => {
    const id = watch.pinFor({ newest, sending, working, landed })
    const pinnable = !!id && !IS_MOBILE && id !== pinnedId
    if (!pinnable || !id) return
    stick()
    setPinnedId(id)
  })
  useLayoutEffect(() => onChange(), [newest, sending])
}
