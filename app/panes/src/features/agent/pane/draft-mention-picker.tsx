import { ComposerSlashPicker } from '@/features/agent/composer/draft/stash/composer-slash-picker'
import type { usePlaceMention } from '@/features/agent/hooks/prompt-assist/use-place-mention'

export function DraftMentionPicker({ place }: { place: ReturnType<typeof usePlaceMention> }) {
  const { mention, reason, picker, pick } = place
  if (!mention.open) return null
  if (reason) {
    return (
      <div className="thread-picker">
        <div className="slash" role="status">
          <p className="tnote">{reason}</p>
        </div>
      </div>
    )
  }
  return (
    <div className="thread-picker">
      <ComposerSlashPicker
        variant={mention.threadsOnly ? 'threads' : 'files'}
        items={picker.items}
        selected={mention.selected}
        query={mention.query}
        onSelect={pick}
      />
    </div>
  )
}
