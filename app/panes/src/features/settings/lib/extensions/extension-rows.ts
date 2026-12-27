import type { ExtensionsRead } from '@/features/settings/lib/extensions/extensions-read'
import {
  addSentence,
  approvedWhen,
  permissionLabel,
  permissionSentence,
} from '@/features/settings/lib/extensions/extension-words'
import { settingRows } from '@/features/settings/lib/extensions/extension-settings'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'

type Row = NativeExtensionsSettings['extensions'][number]
type ExtensionRecord = ExtensionsRead['records'][number]
type Grant = ExtensionsRead['grants'][number]

interface RowContext {
  grants: Grant[]
  failures: Readonly<Record<string, string>>
  host?: string
  settings: Row['settings']
}

const PLAIN_STATES: Readonly<Record<string, Row['state']>> = Object.freeze({
  'needs-newer-crowbar': { tone: 'warning', text: 'Needs a newer Crowbar' },
  running: { tone: 'success', text: 'On' },
  idle: { tone: 'success', text: 'On' },
})

const FAILED_STATES: Readonly<Record<string, string>> = Object.freeze({
  crashed: 'Crashed',
  'queue-failed': 'queue-failed',
})

function stateLine(
  { state, stopped = [] }: ExtensionRecord,
  reason: string | undefined,
): Row['state'] {
  if (stopped.length > 0) {
    const jobs = stopped.map((job) => `${job.name} (${job.reason})`).join(', ')
    return { tone: 'warning', text: `Switched off after crashing 3 times: ${jobs}` }
  }
  if (Object.hasOwn(FAILED_STATES, state)) {
    return { tone: 'error', text: `${FAILED_STATES[state]}: ${reason ?? ''}` }
  }
  if (Object.hasOwn(PLAIN_STATES, state)) return PLAIN_STATES[state]
  return reason ? { tone: 'error', text: `Off: ${reason}` } : { tone: 'plain', text: 'Off' }
}

function permissionOf(grant: Grant): Row['permissions'][number] {
  const approved = grant.state === 'approved'
  return {
    capability: grant.capability,
    label: permissionLabel(grant.capability),
    status: approved ? approvedWhen(grant) : 'Needs approval',
    approved,
  }
}

function askOf(capability: string, tools: Row['tools'], subject: string, host?: string) {
  const label = permissionLabel(capability).toLowerCase()
  const named = capability === 'mcp' && tools.length > 0
  return {
    label: named ? `${label}: ${tools.map((t) => t.name).join(', ')}` : label,
    sentence: permissionSentence(capability, subject, host),
  }
}

function rowOf(record: ExtensionRecord, context: RowContext): Row {
  const { grants, failures, host, settings } = context
  const name = record.name || record.id
  const failure = failures[record.id]
  const state = stateLine(record, failure ?? (record.reason || undefined))
  const enabled = record.desired === 'enabled'
  const asks = grants.some((g) => g.state === 'needs-approval')
  const tools = record.tools ?? []
  return {
    id: record.id,
    name,
    identity: `${record.version} · ${record.author || 'unknown author'}`,
    state,
    enabled,
    needsReview: !enabled && asks,
    updateWaiting: Boolean(record.stagedVersion),
    failure: failure && !state.text.includes(failure) ? failure : undefined,
    permissions: grants.map(permissionOf),
    adds: (record.adds ?? []).map(addSentence),
    asks: grants.map((g) => askOf(g.capability, tools, name, host)),
    tools,
    update: updateOf(record, name, host),
    settings,
  }
}

function updateOf({ staged }: ExtensionRecord, name: string, host?: string): Row['update'] {
  if (!staged) return undefined
  const tools = staged.tools ?? []
  return {
    version: staged.version ?? '',
    adds: (staged.adds ?? []).map(addSentence),
    asks: (staged.grants ?? []).map((grant) => askOf(grant, tools, name, host)),
    tools,
    commands: staged.templates ?? [],
  }
}

interface Shown {
  failures: Readonly<Record<string, string>>
  host?: string
  spaceId?: string
}

export function extensionRows(read: ExtensionsRead, { failures, host, spaceId }: Shown): Row[] {
  const { values } = read
  return read.records.flatMap((record) => {
    if (record.desired === 'uninstalling') return []
    const grants = read.grants.filter((g) => g.extension === record.id)
    const settings = settingRows(record.settings ?? [], values, spaceId)
    return [rowOf(record, { grants, failures, host, settings })]
  })
}
