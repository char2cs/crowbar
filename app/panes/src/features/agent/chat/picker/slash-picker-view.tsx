import { ComposerSlashPicker } from '@/features/agent/composer/draft/stash/composer-slash-picker'
import type { ChatInput } from '@/features/agent/chat/input/chat-input'
import type { ChatComposer } from '@/features/agent/chat/send/chat-composer'

function variantOf({ open, threadsOnly }: ChatComposer['mention']) {
  if (!open) return 'commands'
  return threadsOnly ? 'threads' : 'files'
}

export function SlashPickerView({ composer, input }: { composer: ChatComposer; input: ChatInput }) {
  if (!input.pickerOpen) return null
  return (
    <ComposerSlashPicker
      variant={variantOf(composer.mention)}
      scope={input.scope}
      items={input.picker.items}
      selected={input.picker.selected}
      query={input.picker.query}
      total={composer.slash.total}
      onSelect={input.selectSlashItem}
    />
  )
}
