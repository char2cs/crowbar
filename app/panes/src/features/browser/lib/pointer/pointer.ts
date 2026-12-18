import { browserApi } from '@/lib/browser/browser-bridge'
import { domAgentBody } from '../dom/dom-agent'
import type { PickResult } from '../dom/pick-result'

const PICK_TIMEOUT_MS = 60_000
const CANCEL_TIMEOUT_MS = 5_000
const LABEL_MAX_CHARS = 40
const ELEMENT = 'element'

export async function pickPointer(tabId: string): Promise<PickResult | null> {
  const raw = await browserApi.evaluate(tabId, domAgentBody('pick', {}), PICK_TIMEOUT_MS)
  return JSON.parse(raw) as PickResult | null
}

export function cancelPick(tabId: string): Promise<unknown> {
  return browserApi.evaluate(tabId, domAgentBody('cancelPick', {}), CANCEL_TIMEOUT_MS)
}

function label(result: PickResult): string {
  const [first] = result.items
  if (result.kind === 'text') return result.quote?.slice(0, LABEL_MAX_CHARS) ?? ''
  return first?.name || first?.text || ''
}

function headline(result: PickResult, tab: string): string {
  const count = result.items.length + result.more
  const first = result.items[0]
  const kind = result.kind === ELEMENT ? ((first?.role || first?.tag) ?? ELEMENT) : result.kind
  const tail = result.kind === ELEMENT ? '' : ` · ${count} item${count === 1 ? '' : 's'}`
  return `⌖ ${kind} ${JSON.stringify(label(result))} · ${result.url} · tab ${tab}${tail}`
}

function itemLine(item: PickResult['items'][number], n: number): string {
  const what = item.name || item.text
  return ` ${n + 1} ${item.role || item.tag}${what ? ` ${JSON.stringify(what)}` : ''}`
}

export function formatPointer(result: PickResult, tab: string): string {
  const itemLines = result.kind === ELEMENT ? [] : result.items.map(itemLine)
  const data = {
    v: 1,
    tab,
    url: result.url,
    title: result.title,
    kind: result.kind,
    items: result.items,
    more: result.more,
    box: result.box,
    ...(result.quote ? { quote: result.quote } : {}),
  }
  return [headline(result, tab), ...itemLines, `⌖data ${JSON.stringify(data)}`].join('\n')
}
