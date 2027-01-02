import { useRef, useState, type ChangeEvent } from 'react'
import { Button } from '@/components/ui/button/button'
import { PlusIcon } from '@/features/agent/agent-icons'
import { SEND_DOCUMENT_CHORD } from '@/features/agent/chat/keyboard/send-key'
import { LIMIT_MB } from '@/features/agent/composer/attach/staged/attach-staged'
import { fileSources, itemSource } from '@/features/agent/composer/attach/add/file-sources'
import { MenuPlus } from '@/features/agent/composer/attach/add/menu-plus'
import { ITEM_ICON_PX, messageItems } from '@/features/agent/composer/attach/picker/message-items'
import type { PlusItem } from '@/features/agent/composer/attach/picker/plus-item'
import { MENU_LABEL } from '@/features/agent/composer/attach/picker/plus-menu'
import { PaperclipIcon } from '@phosphor-icons/react'
import { OFFLINE_SEND_REASON } from '@/features/agent/composer/draft/composer-state'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'
import { useHostDotState } from '@/features/hosts/components/use-host-status'
import { hostIsUnreachable } from '@/features/hosts/lib/probe/host-tone'
import { formatChord } from '@/features/keymaps/lib/chord'
import { isPhone } from '@/lib/shell/platform'
import { useShellDraws } from '@/lib/shell/sheet/shell-sheets'
import { useShellSheet } from '@/lib/shell/sheet/use-shell-sheet'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { AddWish } from '@/sdk/wish/ask/add-wish'

const ATTACH = 'Attach'

type OnAttach = (files: DraftFile[]) => Promise<void>

interface Mentions {
  onMentionFile: () => void
  onMentionThread: () => void
  onStartCommand: () => void
}

function draftWish(items: PlusItem[]): AddWish {
  return {
    kind: 'add',
    title: 'Add',
    note: `Images, PDFs, text and code, up to ${LIMIT_MB} MB each.`,
    sources: [...fileSources(), ...items.map(itemSource)],
    files: [],
    attach: { id: 'attach', title: ATTACH, role: 'main', enabled: false },
  }
}

interface DraftActionsProps extends Mentions {
  hostId: string
  sending: boolean
  hasContent: boolean
  onAttach: OnAttach
  onSend: () => void
}

interface AddProps {
  items: PlusItem[]
  onAttach: OnAttach
}

type SheetProps = AddProps & { onClose: () => void }

function answerAdd(answer: WishAnswer, { items, onAttach, onClose }: SheetProps): void {
  if (answer.kind === 'addFiles') {
    const picked = answer.files.map(({ name, path, bytes }) => ({ name, path, size: bytes }))
    return void onAttach(picked).finally(onClose)
  }
  onClose()
  if (answer.kind === 'addFrom') items.find(({ id }) => id === answer.source)?.run()
}

function DraftAddSheet(props: SheetProps) {
  useShellSheet(draftWish(props.items), (answer) => answerAdd(answer, props))
  return null
}

function attachItem(choose: () => void): PlusItem {
  return {
    id: 'attach',
    label: isPhone() ? 'Attach files' : 'Attach files…',
    icon: <PaperclipIcon size={ITEM_ICON_PX} />,
    glyph: 'Paperclip',
    run: choose,
  }
}

function AttachButton({ disabled, items, onAttach }: AddProps & { disabled: boolean }) {
  const inputRef = useRef<HTMLInputElement>(null)
  const isShellDrawn = useShellDraws('add')
  const [isSheetOpen, setSheetOpen] = useState(false)
  const chosen = (event: ChangeEvent<HTMLInputElement>) => {
    void onAttach(Array.from(event.target.files ?? []))
    event.target.value = ''
  }
  const choose = () => inputRef.current?.click()
  return (
    <>
      {isShellDrawn ? (
        <Button
          variant="ghost"
          size="icon-xs"
          className="plusbtn rounded-full"
          aria-label={MENU_LABEL}
          disabled={disabled}
          onClick={() => setSheetOpen(true)}
        >
          <PlusIcon />
        </Button>
      ) : (
        <MenuPlus items={[attachItem(choose), ...items]} disabled={disabled} />
      )}
      <input
        ref={inputRef}
        type="file"
        multiple
        hidden
        aria-label="Attach files"
        onChange={chosen}
      />
      {isSheetOpen && (
        <DraftAddSheet items={items} onAttach={onAttach} onClose={() => setSheetOpen(false)} />
      )}
    </>
  )
}

function useOfflineReason(hostId: string): string | undefined {
  const touch = isPhone()
  const isOffline = hostIsUnreachable(useHostDotState(hostId))
  return touch && isOffline ? OFFLINE_SEND_REASON : undefined
}

export function DraftActions(props: DraftActionsProps) {
  const { hostId, sending, hasContent, onAttach, onSend } = props
  const offlineReason = useOfflineReason(hostId)
  const items = messageItems(props, [])
  return (
    <span className="thread-actions">
      {offlineReason && <output className="offline-reason">{offlineReason}</output>}
      <AttachButton disabled={sending} items={items} onAttach={onAttach} />
      <ComposerActionButton
        idleLabel="Start thread"
        sendKeys={formatChord(SEND_DOCUMENT_CHORD)}
        hasText={hasContent && !sending}
        working={false}
        canStop={false}
        sending={sending}
        sendBlockedReason={offlineReason}
        onSend={onSend}
      />
    </span>
  )
}
