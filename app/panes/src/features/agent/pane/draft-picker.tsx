import { ComposerSlashPicker } from '@/features/agent/composer/draft/stash/composer-slash-picker'
import type { usePlaceCommands } from '@/features/agent/hooks/prompt-assist/use-slash-catalog'
import type { usePlaceMention } from '@/features/agent/hooks/prompt-assist/use-place-mention'

const PICKER_CLASS = 'thread-picker'

function Note({ words }: { words: string }) {
  return (
    <div className={PICKER_CLASS}>
      <div className="slash" role="status">
        <p className="tnote">{words}</p>
      </div>
    </div>
  )
}

function Mentions({ place }: { place: ReturnType<typeof usePlaceMention> }) {
  const { mention, reason, picker, pick } = place
  if (!mention.open) return null
  if (reason) return <Note words={reason} />
  return (
    <div className={PICKER_CLASS}>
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

function Commands({ commands }: { commands: ReturnType<typeof usePlaceCommands> }) {
  const { picker, note, selected, query, total, pick } = commands
  const isTypingArguments = query.includes(' ')
  if (!picker.open || isTypingArguments) return null
  if (picker.items.length === 0) return note ? <Note words={note} /> : null
  return (
    <div className={PICKER_CLASS}>
      <ComposerSlashPicker
        items={picker.items}
        selected={selected}
        query={query}
        total={total}
        note={note}
        onSelect={pick}
      />
    </div>
  )
}

interface DraftPickerProps {
  place: ReturnType<typeof usePlaceMention>
  commands: ReturnType<typeof usePlaceCommands>
}

export function DraftPicker({ place, commands }: DraftPickerProps) {
  return (
    <>
      <Mentions place={place} />
      <Commands commands={commands} />
    </>
  )
}
