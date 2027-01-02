import { ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import type { PromptOutcome } from '@/features/agent/api/prompt/prompt-outcome'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'

type Mishap = 'request' | 'answer' | { status: number; code?: string }

interface Message extends PromptOutcome {
  text: string
  retryOf?: string
}

export interface Reply {
  status: number
  code?: string
  data?: unknown
}

const LOST = 'lost'
const OK = { status: 200 }
const CONFLICT = { status: 409, code: 'conflict' }
const UNKNOWN_ID = { status: 404, code: 'not_found' }
const NO_ROUTE = { status: 404 }
const WITH_PROVIDER = { status: 409, code: 'prompt_with_provider' }

export function messageDaemon({ isOlder = false } = {}) {
  const l = ledger('c1')
  const rows: LedgerRow[] = [l.prompt('r0', 'earlier'), l.start('turn-0', 'r0')]
  const messages = new Map<string, Message>()
  const mishaps: Mishap[] = []
  const sent: string[] = []

  function receive({ clientRequestId, text, retryOf }: Record<string, string>): Reply {
    sent.push(`${text}#${clientRequestId}`)
    const known = messages.get(clientRequestId)
    if (known?.state === 'retracted') return { status: 409, code: 'request_id_conflict' }
    if (known) return OK
    messages.set(clientRequestId, { text, retryOf, state: 'waiting' })
    rows.push(l.queue(clientRequestId, text, { retryOf }))
    return OK
  }

  function giveBack(requestId: string, takeBack: string, isQueueOnly: boolean): Reply {
    const held = messages.get(requestId)
    if (!held) return UNKNOWN_ID
    const answer = { status: 200, data: { state: 'retracted', text: held.text } }
    if (held.state === 'retracted') return held.takeBack === takeBack ? answer : CONFLICT
    if (isQueueOnly && held.state !== 'waiting') return WITH_PROVIDER
    messages.set(requestId, { ...held, state: 'retracted', takeBack })
    rows.push(l.settle(requestId, false, 'retracted'))
    return answer
  }

  function outcomes(ids: string[]): Reply {
    const told = ids.map((id) => {
      const { state = 'unknown', takeBack } = messages.get(id) ?? {}
      return [id, { state, takeBack }]
    })
    return { status: 200, data: Object.fromEntries(told) }
  }

  function serve(url: URL, body: unknown): Reply {
    const [, requestId = '', action = ''] = /\/prompts\/([^/]+)\/(\w+)$/.exec(url.pathname) ?? []
    const isNew = action === 'unqueue' || url.pathname.endsWith('/prompt-outcomes')
    if (isOlder && isNew) return NO_ROUTE
    const takeBack = url.searchParams.get('takeBack') ?? ''
    if (action) return giveBack(requestId, takeBack, action === 'unqueue')
    if (isNew) return outcomes(url.searchParams.getAll('requestId'))
    return receive(body as Record<string, string>)
  }

  function answer(path: string, init?: RequestInit): Reply | typeof LOST {
    const mishap = mishaps.shift()
    if (mishap === 'request') return LOST
    if (typeof mishap === 'object') return mishap
    const reply = serve(new URL(path, 'http://daemon'), JSON.parse(String(init?.body ?? '{}')))
    return mishap === 'answer' ? LOST : reply
  }

  function run(requestId: string): void {
    const held = messages.get(requestId)
    if (!held) return
    messages.set(requestId, { ...held, state: 'pending' })
    rows.push(l.prompt(requestId, held.text))
  }

  return {
    rows,
    sent,
    answer,
    run,
    takeBackElsewhere: (requestId: string) => giveBack(requestId, 'elsewhere', false),
    next: (...these: Mishap[]) => mishaps.push(...these),
    idOf: (text: string) => [...messages].find(([, held]) => held.text === text)?.[0] ?? '',
  }
}

export type MessageDaemon = ReturnType<typeof messageDaemon>
