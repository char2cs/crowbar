import {
  insertableMarkdown,
  LIMIT_MB,
  percentOf,
  rowNote,
  summarize,
} from '@/features/agent/composer/attach/staged/attach-staged'
import { UPLOAD_STATUS, type Staged } from '@/features/agent/composer/attach/staged/staged'
import { useStagedUploads } from '@/features/agent/composer/attach/use-staged-uploads'
import { messageItems } from '@/features/agent/composer/attach/picker/message-items'
import type { PlusItem } from '@/features/agent/composer/attach/picker/plus-item'
import { composerActionItems } from '@/features/agent/composer/slot/composer-action-items'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { useShellSheet } from '@/lib/shell/sheet/use-shell-sheet'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { AddWish } from '@/sdk/wish/ask/add-wish'
import type { WishFileState } from '@/sdk/wish/part/file/wish-file-state'
import type { WishSource } from '@/sdk/wish/part/file/wish-source'
import type { WishIcon } from '@/sdk/wish/part/wish-icon'
import type { WishStagedFile } from '@/sdk/wish/part/file/wish-staged-file'

const TITLE = 'Add'
const NOTE = `Images, PDFs, text and code, up to ${LIMIT_MB} MB each.`

type MessageActions = Parameters<typeof messageItems>[0]

interface AddSheetProps extends MessageActions {
  wsId: string
  chatId: string
  onClose: () => void
  onInsertMarkdown: (markdown: string) => void
}

const symbol = (name: string): WishIcon => ({ kind: 'symbol', name })

function fileSources(): WishSource[] {
  return [
    {
      id: 'photos',
      title: 'Photo library',
      icon: symbol('Images'),
      opens: 'photos',
    },
    {
      id: 'camera',
      title: 'Take a photo',
      icon: symbol('Camera'),
      opens: 'camera',
    },
    {
      id: 'files',
      title: 'Attach files',
      icon: symbol('Paperclip'),
      opens: 'files',
    },
  ]
}

function itemSource({ id, label, glyph, checked }: PlusItem): WishSource {
  return { id, title: label, icon: symbol(checked ? 'Check' : glyph), opens: 'nothing' }
}

function fileState(item: Staged): WishFileState {
  if (item.status === UPLOAD_STATUS.done) return { kind: 'done' }
  if (item.status === UPLOAD_STATUS.bad) return { kind: 'failed', retry: item.retry !== undefined }
  return { kind: 'uploading', percent: percentOf(item) ?? 0 }
}

function stagedFile(item: Staged): WishStagedFile {
  return { id: String(item.id), name: item.name, detail: rowNote(item), state: fileState(item) }
}

function addWish(items: PlusItem[], staged: Staged[]): AddWish {
  const summary = summarize(staged)
  return {
    kind: 'add',
    title: TITLE,
    note: NOTE,
    sources: [...fileSources(), ...items.map(itemSource)],
    files: staged.map(stagedFile),
    hint: summary.hint ?? undefined,
    attach: { id: 'attach', title: summary.attachLabel, role: 'main', enabled: summary.ready },
  }
}

function useMessageItems(props: AddSheetProps): PlusItem[] {
  const run = useSlotFeed((state) => state.run)
  const declared = useSlotFeed((state) => state.actions)
  return messageItems(props, composerActionItems(declared, run)).filter(({ disabled }) => !disabled)
}

export function AddSheet(props: AddSheetProps) {
  const { onClose, onInsertMarkdown } = props
  const staging = useStagedUploads(props.wsId, props.chatId)
  const items = useMessageItems(props)
  const leave = () => {
    staging.abortAll()
    onClose()
  }
  const run = (source: string) => {
    leave()
    items.find(({ id }) => id === source)?.run()
  }
  const attach = () => {
    if (!summarize(staging.items).ready) return
    insertableMarkdown(staging.items).forEach(onInsertMarkdown)
    onClose()
  }
  const onAnswer = (answer: WishAnswer) => {
    switch (answer.kind) {
      case 'addFrom':
        return run(answer.source)
      case 'addFiles':
        return answer.files.forEach(({ path }) => staging.stage({ path }))
      case 'removeFile':
        return staging.remove(Number(answer.file))
      case 'retryFile':
        return staging.items.find(({ id }) => String(id) === answer.file)?.retry?.()
      case 'attach':
        return attach()
      case 'closed':
        return leave()
    }
  }
  useShellSheet(addWish(items, staging.items), onAnswer)
  return null
}
