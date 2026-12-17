import type { EnvTemplateTarget } from './env-template-target'

type QuoteChar = "'" | '"'

interface ScanState {
  quote: QuoteChar | null
  escaped: boolean
}

export const ENV_TEMPLATE_TARGETS: EnvTemplateTarget[] = [
  { id: 'env-example', label: 'Create .env.example', fileName: '.env.example' },
  { id: 'env-local', label: 'Create .env.local', fileName: '.env.local' },
  { id: 'env-development', label: 'Create .env.development', fileName: '.env.development' },
]

const ENV_ASSIGNMENT_PATTERN = /^(\s*(?:export\s+)?[A-Za-z_][A-Za-z0-9_]*\s*=\s*)(.*)$/

export function isEnvFileName(fileName: string): boolean {
  const normalized = fileName.trim().toLowerCase()
  return normalized === '.env' || normalized.startsWith('.env.')
}

function isQuoteChar(char: string): char is QuoteChar {
  return char === "'" || char === '"'
}

function advanceScan(state: ScanState, char: string): ScanState {
  if (state.escaped) return { quote: state.quote, escaped: false }
  if (char === '\\' && state.quote === '"') return { quote: state.quote, escaped: true }
  const togglesQuote = isQuoteChar(char) && (!state.quote || state.quote === char)
  if (togglesQuote) return { quote: state.quote ? null : char, escaped: false }
  return state
}

function startsComment(state: ScanState, value: string, index: number): boolean {
  const followsWhitespace = index === 0 || /\s/.test(value[index - 1] || '')
  return value[index] === '#' && !state.escaped && !state.quote && followsWhitespace
}

function findInlineCommentStart(value: string): number {
  let state: ScanState = { quote: null, escaped: false }
  for (const [index, char] of value.split('').entries()) {
    if (startsComment(state, value, index)) return index === 0 ? index : index - 1
    state = advanceScan(state, char)
  }
  return -1
}

function templateLine(line: string): string {
  if (!line.trim() || line.trimStart().startsWith('#')) return line

  const assignment = line.match(ENV_ASSIGNMENT_PATTERN)
  if (!assignment) return line

  const [, prefix, value] = assignment
  const commentStart = findInlineCommentStart(value)
  const comment = commentStart >= 0 ? value.slice(commentStart) : ''
  return `${prefix}${comment}`
}

export function buildEnvTemplateContent(content: string): string {
  const hasTrailingNewline = content.endsWith('\n')
  const lines = content.replace(/\r\n/g, '\n').split('\n')
  if (hasTrailingNewline) lines.pop()

  return `${lines.map(templateLine).join('\n')}${hasTrailingNewline ? '\n' : ''}`
}
