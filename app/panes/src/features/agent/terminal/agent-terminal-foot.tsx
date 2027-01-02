import type { ComponentProps } from 'react'
import { createPortal } from 'react-dom'
import { ProviderBar } from '@/features/agent/controls/provider/provider-bar'
import { useModelHot } from '@/features/agent/trays/queue/use-model-hot'

interface AgentTerminalFootProps {
  chatId: string
  slot: HTMLElement
  footer: ComponentProps<typeof ProviderBar>
}

export function AgentTerminalFoot({ chatId, slot, footer }: AgentTerminalFootProps) {
  const modelHot = useModelHot(chatId)
  return createPortal(
    <div className="agent-chat terminal-foot">
      <div className="dock">
        <ProviderBar {...footer} modelHot={modelHot} />
      </div>
    </div>,
    slot,
  )
}
