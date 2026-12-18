import type { ChatFeed } from '@/features/agent/stores/lib/chat-feed'
import type { OutboxItem } from '@/features/agent/stores/lib/outbox-item'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
import type { Expansion } from '@/features/agent/stores/lib/expansion'

export interface ChatStoreState {
  feeds: Record<string, ChatFeed>
  outbox: Record<string, OutboxItem[]>
  presentations: Record<string, ChatPresentation>
  expanded: Record<string, Record<string, Expansion>>
}
