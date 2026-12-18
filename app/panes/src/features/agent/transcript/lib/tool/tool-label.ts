import type { ToolCallBody } from '@/features/agent/api/row/tool-call-body'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'

const VERBS: Partial<Record<ToolItem['family'], [string, string, string]>> = {
  read: ['Reading', 'Read', 'Read'],
  edit: ['Editing', 'Edited', 'Edit'],
  execute: ['Running', 'Ran', 'Run'],
  search: ['Searching for', 'Searched', 'Search'],
  fetch: ['Fetching', 'Fetched', 'Fetch'],
  subagent: ['Running subagent', 'Ran subagent', 'Subagent'],
}

const CREATE: [string, string, string] = ['Creating', 'Created', 'Create']

const MS_PER_SECOND = 1000
const MS_PER_MINUTE = 60_000
const MCP_PREFIX = /^mcp__.+?__/
const CAMEL_BOUNDARY = /([a-z0-9])([A-Z])/g
const ASSIGNMENT = /^[A-Za-z_][A-Za-z0-9_]*=/
const SHELL_FLAG = /^-\w*c\w*$/
const WORDS = /"([^"]*)"|'([^']*)'|(\S+)/g
const SHELLS = ['bash', 'sh', 'zsh', 'dash']
const WRAPPERS = ['sudo', 'env']
const LOCATED_FAMILIES: ToolItem['family'][] = ['read', 'edit', 'search']

const writesNewFile = (diff = '') => {
  if (diff.startsWith('--- /dev/null\n')) return true
  const hunks = diff.match(/^@@ .*$/gm) ?? []
  return hunks.length === 1 && (hunks[0]?.startsWith('@@ -0,0 ') ?? false)
}

export interface ToolLabel {
  verb: string
  subject?: { full: string; display: string }
}

type Subject = ToolLabel['subject']

function humanizeToolName(name: string): string {
  const words = name
    .replace(MCP_PREFIX, '')
    .replace(CAMEL_BOUNDARY, '$1 $2')
    .replace(/[_-]+/g, ' ')
    .trim()
    .toLowerCase()
  return words ? `${words[0]?.toUpperCase()}${words.slice(1)}` : ''
}

const basename = (word: string) => word.split('/').pop() ?? word

const isWrapperArg = (word: string) => word.startsWith('-') || word.includes('=')

function skipWrapperArgs(words: string[], from: number): number {
  let i = from
  while (i < words.length && isWrapperArg(words[i] ?? '')) i++
  return i
}

function skipPrefix(words: string[], at: number): number {
  const word = words[at] ?? ''
  if (WRAPPERS.includes(basename(word))) return skipWrapperArgs(words, at + 1)
  if (ASSIGNMENT.test(word)) return at + 1
  return at
}

const isShellInvocation = (words: string[], at: number) =>
  SHELLS.includes(basename(words[at] ?? '')) && SHELL_FLAG.test(words[at + 1] ?? '')

const wordOf = (match: RegExpMatchArray) => match[1] ?? match[2] ?? match[3] ?? ''

function commandProgramName(cmd: string): string {
  const line = cmd.trim().split('\n')[0] ?? ''
  const words = [...line.matchAll(WORDS)].map(wordOf)
  let i = 0
  while (i < words.length) {
    const next = skipPrefix(words, i)
    if (next === i && isShellInvocation(words, i)) return commandProgramName(words[i + 2] ?? '')
    if (next === i) break
    i = next
  }
  const [program, ...args] = words.slice(i)
  if (program === undefined) return ''
  return [basename(program), ...args].join(' ')
}

function hostOf(target: string): { host: string; more: boolean } | undefined {
  try {
    const url = new URL(target)
    return { host: url.host, more: url.pathname.length > 1 || url.search !== '' }
  } catch {
    return undefined
  }
}

const isDone = (status: ToolItem['status']) => status === 'ok' || status === 'error'

function locationSubject(body: ToolCallBody): Subject {
  const location = body.locations?.[0]
  if (!location) return undefined
  const line = location.line ? ` L${location.line}` : ''
  const others = (body.locations?.length ?? 0) - 1
  const more = others > 0 ? ` +${others}` : ''
  return {
    full: `${location.path}${location.line ? `:${location.line}` : ''}${more}`,
    display: `${location.path}${line}${more}`,
  }
}

function executeSubject(body: ToolCallBody, target: string): Subject {
  const shown = body.title || commandProgramName(target) || target
  return shown ? { full: target || shown, display: shown } : undefined
}

function fetchSubject(target: string, status: ToolItem['status']): Subject {
  const url = hostOf(target)
  if (!url) return undefined
  return { full: target, display: isDone(status) && url.more ? `${url.host}/…` : url.host }
}

function subjectOf(item: ToolItem): Subject {
  const { body, family, status } = item
  const located = LOCATED_FAMILIES.includes(family) ? locationSubject(body) : undefined
  if (located) return located
  const target = body.target?.trim() ?? ''
  if (family === 'execute') return executeSubject(body, target)
  if (family === 'subagent' && body.title) return { full: body.title, display: body.title }
  if (!target) return undefined
  if (family === 'search') return { full: target, display: `"${target}"` }
  const fetched = family === 'fetch' ? fetchSubject(target, status) : undefined
  return fetched ?? { full: target, display: target }
}

const mcpTool = (body: ToolCallBody) => body.mcpTool || humanizeToolName(body.name ?? '')

export function toolLabel(item: ToolItem): ToolLabel {
  const { body, family, status } = item
  if (family === 'mcp') {
    const tool = mcpTool(body)
    return { verb: body.mcpServer || 'MCP', subject: { full: tool, display: tool } }
  }
  const verbs = family === 'edit' && writesNewFile(body.diff) ? CREATE : VERBS[family]
  const verb = verbs
    ? verbs[status === 'running' ? 0 : isDone(status) ? 1 : 2]
    : humanizeToolName(body.name ?? '') || 'Tool'
  return { verb, subject: subjectOf(item) }
}

const asText = ({ verb, subject }: ToolLabel, family: ToolItem['family']) =>
  family === 'mcp'
    ? `${verb} · ${subject?.display ?? ''}`
    : [verb, subject?.display].filter(Boolean).join(' ')

export const liveLabel = (item: ToolItem) =>
  asText(toolLabel({ ...item, status: 'running' }), item.family)

export const labelText = (item: ToolItem) => asText(toolLabel(item), item.family)

const addsLine = (line: string) => line.startsWith('+') && !line.startsWith('+++')
const removesLine = (line: string) => line.startsWith('-') && !line.startsWith('---')

export function diffStat(diff: string): { added: number; removed: number } {
  const lines = diff.split('\n')
  return { added: lines.filter(addsLine).length, removed: lines.filter(removesLine).length }
}

export function formatDuration(ms: number | undefined): string {
  if (!ms || ms < 0) return ''
  if (ms < MS_PER_SECOND) return `${ms}ms`
  if (ms < MS_PER_MINUTE) return `${(ms / MS_PER_SECOND).toFixed(1)}s`
  const minutes = Math.floor(ms / MS_PER_MINUTE)
  const seconds = Math.round((ms % MS_PER_MINUTE) / MS_PER_SECOND)
  return seconds === 0 ? `${minutes}m` : `${minutes}m ${seconds}s`
}
