import { ComposerSlashPicker } from '@/features/agent/composer/composer-slash-picker'
import type { ChatInput } from '@/features/agent/chat/use-chat-input'
import type { ChatComposer } from '@/features/agent/chat/use-chat-state'

export function SlashPickerView({ composer, input }: { composer: ChatComposer; input: ChatInput }) {
  if (!input.pickerOpen) return null
  return (
    <ComposerSlashPicker
      variant={composer.mention.open ? 'files' : 'commands'}
      scope={input.scope}
      items={input.picker.items}
      selected={input.picker.selected}
      query={input.picker.query}
      total={composer.slash.total}
      onSelect={input.selectSlashItem}
    />
  )
}
