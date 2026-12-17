import { ComposerStashPicker } from '@/features/agent/composer/composer-stash-picker'
import type { ChatComposer } from '@/features/agent/chat/use-chat-state'

export function StashPickerView({ composer }: { composer: ChatComposer }) {
  if (!composer.stashPickerOpen) return null
  return (
    <ComposerStashPicker
      items={composer.stashes}
      onSelect={composer.restoreStash}
      onClose={composer.closeStashPicker}
    />
  )
}
