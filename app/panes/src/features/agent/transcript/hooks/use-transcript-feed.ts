import { useSyncExternalStore } from 'react'
import { useWorkHandover } from '@/features/agent/hooks/work/use-work-handover'
import type { TranscriptScrollPosition } from '@/features/agent/hooks/transcript/transcript-scroll-position'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import { useOutboxPin } from '@/features/agent/transcript/hooks/pin/use-outbox-pin'
import { usePinRelease, usePinState } from '@/features/agent/transcript/hooks/pin/use-pin-state'
import { useTranscriptRows } from '@/features/agent/transcript/hooks/use-transcript-rows'
import { useTranscriptScroll } from '@/features/agent/transcript/hooks/pin/use-transcript-scroll'

interface FeedQuery {
  chatId: string
  working: boolean
  status?: ChatFeed['status']
  visible?: boolean
  initialScrollPosition?: TranscriptScrollPosition | null
  onScrollPositionChange?: (position: TranscriptScrollPosition) => void
}

export function useTranscriptFeed(query: FeedQuery) {
  const { chatId, working } = query
  const model = useTranscriptRows({ chatId, working })
  const handover = useWorkHandover(model.display)
  const pin = usePinState({ chatId, working })
  const scroll = useTranscriptScroll({
    loadingHistory: query.status === 'connecting',
    initialPosition: query.initialScrollPosition,
    onPositionChange: query.onScrollPositionChange,
    visible: query.visible,
    arriving: working || (pin.pinnedId !== null && !pin.turnOver),
  })
  const { anchor } = scroll
  const holding = useSyncExternalStore(anchor.subscribe, anchor.holdsBottom)
  const away = useSyncExternalStore(anchor.subscribe, anchor.awayFromEnd)
  const released = usePinRelease({ ...pin, holding })
  const landed = (id: string) => !!model.items?.has(id)
  useOutboxPin({ chatId, ...pin, working, landed, stick: anchor.stick })
  return { model, handover, pin, scroll, away, released }
}
