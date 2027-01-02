import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import type { RefusedSend } from '@/features/agent/stores/sending/refused-send'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'
import type { ChatPresentation } from '@/features/settings/lib/chat-presentation'
import type { TranscriptScrollPosition } from '@/features/agent/hooks/transcript/transcript-scroll-position'
import type { Expansion } from '@/features/agent/stores/prompt/expansion'

export interface ChatStoreState {
  feeds: Record<string, ChatFeed>
  sending: Record<string, SendingItem[]>
  unanswered: Record<string, UnansweredSend[]>
  refused: Record<string, RefusedSend>
  presentations: Record<string, ChatPresentation>
  expanded: Record<string, Record<string, Expansion>>
  scrollPositions: Record<string, TranscriptScrollPosition>
}
