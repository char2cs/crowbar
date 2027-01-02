import { WorkingLine } from '@/features/agent/activity/working-line'
import { useWorkingLineFacts } from '@/features/agent/chat/input/use-composer-facts'
import { useDisplayRows } from '@/features/agent/hooks/chat/use-chat-feed'
import { StepLines } from '@/features/agent/transcript/rows/work/steps/step-lines'
import { isPhone } from '@/lib/shell/platform'

export function ChatWorkingLine({ chatId, connecting }: { chatId: string; connecting?: string }) {
  const facts = useWorkingLineFacts(chatId)
  const last = useDisplayRows(chatId).at(-1)
  const openWork =
    last?.open && last.members
      ? { chatId, id: last.id, members: last.members, earlier: last.earlier }
      : undefined
  return (
    <>
      {openWork && isPhone() && <StepLines key={openWork.id} {...openWork} />}
      <WorkingLine {...facts} connecting={connecting} openWork={openWork} />
    </>
  )
}
