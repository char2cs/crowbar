import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import { hostIdForProject } from '@/lib/host/host-resolve'
import type { SlotChoice } from '@/sdk/slot/composer/slot-choice'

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

function requestOf(source: ChoiceSource): RequestInit {
  const { action, spaceId, folderId } = source
  return {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id: action, origin: 'page', spaceId, folderId }),
  }
}

export async function loadChoices(source: ChoiceSource): Promise<SlotChoice[]> {
  const path = `/v1/ext/${encodeURIComponent(source.extensionId)}/action`
  const url = qualify(hostIdForProject(source.spaceId), path)
  const answer = await apiFetch<{ value: string }>(url, requestOf(source))
  const listed: unknown = JSON.parse(answer.value)
  return Array.isArray(listed) ? listed.flatMap((raw) => asChoice(raw) ?? []) : []
}
