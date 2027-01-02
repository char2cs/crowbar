import type { ComponentProps } from 'react'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { StepLines } from '@/features/agent/transcript/rows/work/steps/step-lines'
import { WorkGroupRow } from '@/features/agent/transcript/rows/work/work-group-row'
import { isPhone } from '@/lib/shell/platform'

function useOfRunningTurn(chatId: string, members: string[]): boolean {
  return useChatStore((s) => {
    const feed = s.feeds[chatId]
    const running = feed?.facts.running?.turnId
    return running !== undefined && feed?.items.get(members[0] ?? '')?.turnId === running
  })
}

export function TurnWork(props: ComponentProps<typeof WorkGroupRow>) {
  const running = useOfRunningTurn(props.chatId, props.members)
  if (running && isPhone()) return <StepLines {...props} />
  return <WorkGroupRow {...props} />
}
