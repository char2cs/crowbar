import { useState, useSyncExternalStore } from 'react'
import { CodeIcon } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/entries/chat-pane/chat-pane-header.tsx
import { InlineRenameInput } from '@/components/sidebar/row/inline-rename-input'
import { performRenameChat } from '@/components/sidebar/row/row-actions'
import { Button } from '@/components/ui/button/button'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat/chat-title-text'
import { ChatHeaderSlot } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChipRoute } from '@/features/tabs/components/chip/chip-route'
import { ActionChip } from '@/features/tabs/components/chip/action-chip'
import { isActionChip } from '@/features/tabs/components/chip/is-action-chip'
import { useChatThreadHeaderModel } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'
import { cn } from '@/lib/styling/class-names'
=======
import { InlineRenameInput } from '@/components/sidebar/row/inline-rename-input'
import { performRenameChat } from '@/components/sidebar/row/row-actions'
import { Button } from '@/components/ui/button/button'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat/chat-title-text'
import { ChatHeaderSlot } from '@/features/agent/hooks/pane/chat-header-slot'
import { ChipRoute } from '@/features/tabs/components/chip/chip-route'
import { ActionChip, isActionChip } from '@/features/tabs/components/chip/action-chip'
import { useChatThreadHeaderModel } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'
import { cn } from '@/lib/styling/class-names'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/entries/chat-pane-header.tsx
import '@/features/agent/styles/chat-header.css'

interface ChatPaneHeaderProps {
  chatId: string
  wsId: string | null
  chips?: SlotChip[]
  onChip?: (action: string) => void
  onToggleIde?: () => void
}

const NO_CHIPS: SlotChip[] = []

export function useThreadChips(
  client: Pick<PaneClient, 'threadChips' | 'onThreadChips'>,
): SlotChip[] {
  return useSyncExternalStore(
    (onChange) => client.onThreadChips(onChange),
    () => client.threadChips(),
  )
}

export function ChatPaneHeader({
  chatId,
  wsId,
  chips = NO_CHIPS,
  onChip,
  onToggleIde,
}: ChatPaneHeaderProps) {
  const { title, route } = useChatThreadHeaderModel(chatId)
  const routes = chips.filter((chip) => !isActionChip(chip))
  const actions = chips.filter(isActionChip)
  return (
    <header className="chat-header" data-swipe="handle">
      <div className="names">
        <HeaderTitle chatId={chatId} title={title} />
        <HeaderRoute routes={routes} project={route?.name} />
      </div>
      {onChip &&
        actions.map((chip) => (
          <ActionChip key={chip.extensionId + chip.action} chip={chip} onRun={onChip} />
        ))}
      <ChatHeaderSlot />
      {wsId && onToggleIde && (
        <Button
          variant="outline"
          className="chip"
          aria-label="Open IDE shell"
          tooltip="Open IDE shell"
          tooltipSide="bottom"
          onClick={onToggleIde}
        >
          <CodeIcon className="size-3.5" />
        </Button>
      )}
    </header>
  )
}

function HeaderTitle({ chatId, title }: { chatId: string; title: string | null }) {
  const [renaming, setRenaming] = useState(false)
  const rename = (name: string) => {
    setRenaming(false)
    if (name !== title) void performRenameChat(chatId, name)
  }
  if (!renaming || title === null) {
    return (
      <span className={cn(CHAT_TITLE_TEXT, 'truncate')} onDoubleClick={() => setRenaming(true)}>
        {title}
      </span>
    )
  }
  return (
    <InlineRenameInput
      defaultValue={title}
      className={CHAT_TITLE_TEXT}
      onConfirm={rename}
      onCancel={() => setRenaming(false)}
    />
  )
}

function HeaderRoute({ routes, project }: { routes: SlotChip[]; project: string | undefined }) {
  if (routes.length === 0 && !project) return null
  return (
    <span className="route">
      {routes.length > 0 ? (
        routes.map((chip) => <ChipRoute key={chip.extensionId} chip={chip} />)
      ) : (
        <span className="truncate">{project}</span>
      )}
    </span>
  )
}
