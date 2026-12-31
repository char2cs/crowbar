import { useRef, useState, type ChangeEvent } from 'react'
import { Button } from '@/components/ui/button/button'
import { PlusIcon } from '@/features/agent/agent-icons'
import { SEND_DOCUMENT_CHORD } from '@/features/agent/chat/keyboard/send-key'
import { LIMIT_MB } from '@/features/agent/composer/attach/staged/attach-staged'
import { fileSources } from '@/features/agent/composer/attach/add/file-sources'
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

const DRAFT_ADD: AddWish = {
  kind: 'add',
  title: 'Add',
  note: `Images, PDFs, text and code, up to ${LIMIT_MB} MB each.`,
  sources: fileSources(),
  files: [],
  attach: { id: 'attach', title: ATTACH, role: 'main', enabled: false },
}

type OnAttach = (files: DraftFile[]) => Promise<void>

interface DraftActionsProps {
  hostId: string
  sending: boolean
  hasContent: boolean
  onAttach: OnAttach
  onSend: () => void
}

function DraftAddSheet({ onAttach, onClose }: { onAttach: OnAttach; onClose: () => void }) {
  const onAnswer = (answer: WishAnswer) => {
    if (answer.kind !== 'addFiles') return onClose()
    const picked = answer.files.map(({ name, path, bytes }) => ({ name, path, size: bytes }))
    void onAttach(picked).finally(onClose)
  }
  useShellSheet(DRAFT_ADD, onAnswer)
  return null
}

function AttachButton({ disabled, onAttach }: { disabled: boolean; onAttach: OnAttach }) {
  const inputRef = useRef<HTMLInputElement>(null)
  const isShellDrawn = useShellDraws('add')
  const [isSheetOpen, setSheetOpen] = useState(false)
  const chosen = (event: ChangeEvent<HTMLInputElement>) => {
    void onAttach(Array.from(event.target.files ?? []))
    event.target.value = ''
  }
  return (
    <>
      <Button
        variant="ghost"
        size="icon-xs"
        className="plusbtn rounded-full"
        aria-label={ATTACH}
        tooltip={ATTACH}
        disabled={disabled}
        onClick={() => (isShellDrawn ? setSheetOpen(true) : inputRef.current?.click())}
      >
        <PlusIcon />
      </Button>
      <input
        ref={inputRef}
        type="file"
        multiple
        hidden
        aria-label="Attach files"
        onChange={chosen}
      />
      {isSheetOpen && <DraftAddSheet onAttach={onAttach} onClose={() => setSheetOpen(false)} />}
    </>
  )
}

function useOfflineReason(hostId: string): string | undefined {
  const touch = isPhone()
  const isOffline = hostIsUnreachable(useHostDotState(hostId))
  return touch && isOffline ? OFFLINE_SEND_REASON : undefined
}

export function DraftActions({ hostId, sending, hasContent, onAttach, onSend }: DraftActionsProps) {
  const offlineReason = useOfflineReason(hostId)
  return (
    <span className="thread-actions">
      {offlineReason && <output className="offline-reason">{offlineReason}</output>}
      <AttachButton disabled={sending} onAttach={onAttach} />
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
