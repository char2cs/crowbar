import { chatMarkdownToValue } from '@/features/agent/composer/plate/chat-composer-serialization'

const PARSE_BUDGET = 16
const LENGTH_CAP = 2000
const NEEDLESS_ESCAPE = /\\[!-/:-@[-`{-~]/g

interface Search {
  md: string
  target: string
  dropped: Set<number>
  budget: number
}

const readValue = (text: string) => JSON.stringify(chatMarkdownToValue(text))

const without = (md: string, skip: Set<number>) =>
  md
    .split('')
    .filter((_, index) => !skip.has(index))
    .join('')

function escapesIn(md: string): number[] {
  return [...md.matchAll(NEEDLESS_ESCAPE)].map((match) => match.index)
}

function tryDrop(search: Search, group: number[]): void {
  if (group.length === 0 || search.budget === 0) return
  search.budget--
  const trial = without(search.md, new Set([...search.dropped, ...group]))
  if (readValue(trial) === search.target) {
    for (const index of group) search.dropped.add(index)
    return
  }
  if (group.length === 1) return
  const half = Math.ceil(group.length / 2)
  tryDrop(search, group.slice(0, half))
  tryDrop(search, group.slice(half))
}

function withoutNeedlessEscapes(md: string): string {
  const escapes = md.length > LENGTH_CAP ? [] : escapesIn(md)
  if (escapes.length === 0) return md
  const search = { md, target: readValue(md), dropped: new Set<number>(), budget: PARSE_BUDGET }
  tryDrop(search, escapes)
  return without(md, search.dropped)
}

class SendMemo {
  private draft = ''
  private sent = ''

  resolve(draft: string): string {
    if (this.draft === draft) return this.sent
    this.sent = withoutNeedlessEscapes(draft)
    this.draft = draft
    return this.sent
  }
}

const memo = new SendMemo()

export function chatPromptToSend(draft: string): string {
  return memo.resolve(draft)
}
