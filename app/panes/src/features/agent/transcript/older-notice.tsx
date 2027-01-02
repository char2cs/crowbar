import { Button } from '@/components/ui/button/button'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { loadOlder } from '@/features/agent/stores/feed/chat-feed'

export function OlderNotice({ chatId }: { chatId: string }) {
  const missing = useChatStore((s) => s.feeds[chatId]?.older === 'missing')
  if (!missing) return null
  return (
    <p className="row-preview-note" role="status">
      <span>Couldn’t load older messages.</span>
      <Button variant="link" size="xs" onClick={() => void loadOlder(chatId)}>
        Try again
      </Button>
    </p>
  )
}
