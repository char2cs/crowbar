import { ComposerStashPicker } from '@/features/agent/composer/draft/stash/composer-stash-picker'
import type { ChatComposer } from '@/features/agent/chat/send/chat-composer'

export function StashPickerView({ composer }: { composer: ChatComposer }) {
  if (!composer.stashPickerOpen) return null
  return (
    <ComposerStashPicker
      items={composer.stashes}
      onSelect={composer.restoreStash}
      onClose={composer.closeStashPicker}
      onFocusLost={() => composer.editorRef.current?.focus()}
    />
  )
}
