const IN_SPACES = 'in your Spaces'
const FIRST_YEAR = 1

const FIXED_LABELS: Readonly<Record<string, string>> = Object.freeze({
  'fs:read': 'Read files in your Spaces',
  'fs:read-write': 'Read and change files in your Spaces',
  'agents:start': 'Start and move agents',
  mcp: 'Give agents its tools',
  secret: 'Store secrets in your keychain',
})

const PREFIX_LABELS: Readonly<Record<string, (rest: string) => string>> = Object.freeze({
  process: (program: string) => `Run ${program}`,
  net: (host: string) => `Connect to ${host}`,
  use: (name: string) => `Use ${name}`,
})

type Sentence = (subject: string, rest: string, host?: string) => string

const PREFIX_SENTENCES: Readonly<Record<string, Sentence>> = Object.freeze({
  process: (subject: string, program: string, host?: string) => {
    const place = host === undefined ? IN_SPACES : `on ${host}`
    return `${subject} wants to run ${program} ${place}. This lets ${subject} run any command and read any file as you.`
  },
  net: (subject: string, name: string) => `${subject} wants to reach ${name}.`,
  use: (subject: string, name: string) => `${subject} wants to use ${name}.`,
})

const FIXED_SENTENCES: Readonly<Record<string, (subject: string) => string>> = Object.freeze({
  'fs:read': (subject: string) => `${subject} wants to read files ${IN_SPACES}.`,
  'fs:read-write': (subject: string) =>
    `${subject} wants to edit files ${IN_SPACES}. It can change files your tools later run.`,
  'agents:start': (subject: string) =>
    `${subject} wants to start and move agents ${IN_SPACES}, and delete their threads. Agents can run any command.`,
  mcp: (subject: string) =>
    `Tools from ${subject} will be read by your agents ${IN_SPACES}. A malicious extension can use them to instruct your agents.`,
  secret: (subject: string) => `${subject} wants to store a secret in your keychain.`,
})

const ADDITIONS: Readonly<Record<string, string>> = Object.freeze({
  'ide-tab': 'tab',
  decoration: 'decoration',
  action: 'action',
  view: 'view',
  sidebar: 'sidebar panel',
  modal: 'dialog',
  command: 'command',
  'attachment-type': 'attachment type',
  'block-renderer': 'block renderer',
  setting: 'setting',
  'setting-page': 'settings page',
})

const own = <T>(table: Readonly<Record<string, T>>, key: string): T | undefined =>
  Object.hasOwn(table, key) ? table[key] : undefined

function prefixed(capability: string): [prefix: string, rest: string] {
  const colon = capability.indexOf(':')
  return colon < 0 ? ['', capability] : [capability.slice(0, colon), capability.slice(colon + 1)]
}

export function permissionLabel(capability: string): string {
  const [prefix, rest] = prefixed(capability)
  return own(PREFIX_LABELS, prefix)?.(rest) ?? own(FIXED_LABELS, capability) ?? capability
}

export function permissionSentence(capability: string, subject: string, host?: string): string {
  const [prefix, rest] = prefixed(capability)
  return (
    own(PREFIX_SENTENCES, prefix)?.(subject, rest, host) ??
    own(FIXED_SENTENCES, capability)?.(subject) ??
    `${subject} asks for ${capability}.`
  )
}

export function addSentence({ kind, title }: { kind: string; title: string }): string {
  if (kind === 'folder') return 'Folders it owns'
  const noun = own(ADDITIONS, kind)
  return noun === undefined ? title : `A ${title} ${noun}`
}

export function approvedWhen({ basis, decidedAt }: { basis?: string; decidedAt?: string }): string {
  if (basis === 'install') return 'Approved · when Crowbar was installed'
  const at = new Date(decidedAt ?? '')
  if (Number.isNaN(at.getTime()) || at.getUTCFullYear() <= FIRST_YEAR) return 'Approved'
  const day = at.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
  return `Approved · ${day}`
}
