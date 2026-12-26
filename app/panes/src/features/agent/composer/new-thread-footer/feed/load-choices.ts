import { runAction } from '@/lib/api/extension/run-action'
import type { SlotChoice } from '@/sdk/slot/slot-choice'

interface ChoiceSource {
  extensionId: string
  action: string
  spaceId: string
  folderId: string
}

function isText(value: unknown): value is string {
  return typeof value === 'string'
}

function asChoice(raw: unknown): SlotChoice | null {
  if (typeof raw !== 'object' || raw === null) return null
  const { value, label, icon, enabled } = raw as Record<string, unknown>
  if (!isText(value) || !isText(label)) return null
  return { value, label, enabled: enabled !== false, ...(isText(icon) && { icon }) }
}

export async function loadChoices(source: ChoiceSource): Promise<SlotChoice[]> {
  const answer = await runAction<{ value: string }>({ ...source, origin: 'page' })
  const listed: unknown = JSON.parse(answer.value)
  return Array.isArray(listed) ? listed.flatMap((raw) => asChoice(raw) ?? []) : []
}
