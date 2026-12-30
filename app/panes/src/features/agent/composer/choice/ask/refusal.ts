import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'

export function refuses({ kind }: AgentChoiceOption): boolean {
  return kind === 'deny' || kind === 'decline'
}

export function refusalsOf({ choice }: AskItem): string[] {
  const isPermission = choice.answerable && choice.kind === 'tool_permission'
  if (!isPermission) return []
  return choice.options
    .filter(refuses)
    .slice(0, 1)
    .map(({ id }) => id)
}

export function takesWordsInstead(asks: AskItem[]): boolean {
  return asks.length > 0 && asks.every((ask) => refusalsOf(ask).length > 0)
}
