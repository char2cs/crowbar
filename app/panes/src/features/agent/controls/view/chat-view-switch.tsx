import { createPortal } from 'react-dom'
<<<<<<< HEAD:app/panes/src/features/agent/controls/chat-view-switch.tsx
import { useChatHeaderSlotElement } from '@/features/agent/hooks/pane/chat-header-slot'
import { ViewSwitch } from '@/features/agent/controls/view/view-switch'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
=======
import { useChatHeaderSlotElement } from '@/features/agent/hooks/pane/chat-header-slot'
import { ViewSwitch } from '@/features/agent/controls/view/view-switch'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/view/chat-view-switch.tsx

interface ChatViewSwitchProps {
  presentation: ChatPresentation
  splitEnabled: boolean
  handoverBlocked?: boolean
  hasTerminal: boolean
  onSelect: (next: ChatPresentation) => void
}

export function ChatViewSwitch({
  presentation,
  splitEnabled,
  handoverBlocked,
  hasTerminal,
  onSelect,
}: ChatViewSwitchProps) {
  const headerSlot = useChatHeaderSlotElement()
  const hidden = IS_MOBILE || presentation === 'terminal' || !hasTerminal
  if (hidden) return null
  const switcher = (
    <ViewSwitch
      presentation={presentation}
      splitEnabled={splitEnabled}
      handoverBlocked={handoverBlocked}
      onSelect={onSelect}
    />
  )
  if (headerSlot) return createPortal(switcher, headerSlot)
  return <div className="absolute top-2 right-3 z-10">{switcher}</div>
}
