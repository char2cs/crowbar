import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { FeedDelta } from '@/features/agent/api/feed/feed-delta'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { RowBodies } from '@/features/agent/api/row/row-bodies'
import type { RowKind } from '@/features/agent/api/row/row-kind'
import { applyFeedFrame } from '@/features/agent/stores/feed/feed-folds'
import { applyRow } from '@/features/agent/stores/fold/feed-fold'
import { askItemId } from '@/features/agent/stores/item/transcript-items'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'

export function ledger(chatId = 'chat-1', from = 1) {
  let seq = from - 1
  const at = (n: number) => new Date(Date.UTC(2026, 9, 1, 12, 0, n)).toISOString()
  function row<K extends RowKind>(
    kind: K,
    body: RowBodies[K],
    extra: { turnId?: string; scope?: string } = {},
  ): LedgerRow<K> {
    seq += 1
    return { chatId, seq, kind, at: at(seq), body, ...extra }
  }
  return {
    row,
    get seq() {
      return seq
    },
    prompt: (requestId: string, text: string, retryOf?: string) =>
      row('user_message', { requestId, text, origin: 'crowbar', ...(retryOf && { retryOf }) }),
    queue: (requestId: string, text: string, extra: { first?: boolean; retryOf?: string } = {}) =>
      row('prompt_queued', { requestId, text, ...extra }),
    hold: (reason: string, requestId?: string, detail?: string) =>
      row('queue', { phase: 'held', reason, requestId, detail }),
    release: () => row('queue', { phase: 'released' }),
    start: (turnId: string, requestId?: string) =>
      row('turn_started', { requestId, provider: 'fake' }, { turnId }),
    text: (turnId: string, messageId: string, index: number, text: string, final = false) =>
      row('assistant_text', { messageId, index, text, final }, { turnId }),
    tool: (turnId: string, toolId: string, phase: 'pre' | 'post' | 'fail', name = 'Read') =>
      row('tool_call', { toolId, phase, name, kind: 'read' }, { turnId }),
    end: (turnId: string, status: 'done' | 'interrupted' = 'done') =>
      row('turn_ended', { status }, { turnId }),
    settle: (requestId: string, consumed = true, reason = '') =>
      row('prompt_settled', { requestId, consumed, reason }),
    retract: (turnId: string) =>
      row('turn_ended', { status: 'interrupted', reason: 'retracted' }, { turnId }),
    runner: (runnerId: string, launchModel = '') =>
      row('runner_started', {
        ...{ runnerId, provider: 'p', terminalSession: '', launchModel },
        ...{ launchEffort: '', launchPermissionLevel: '', resumeSessionId: '' },
      }),
    ask: (askId: string, turnId = 'turn-1') =>
      row(
        'ask',
        {
          ...{ askId, event: 'permission', kind: 'tool_permission', toolName: 'Bash' },
          ...{ answerable: true, options: [{ id: 'y', kind: 'allow' }] },
        },
        { turnId },
      ),
    answer: (askId: string, ...optionIds: string[]) =>
      row('ask_resolved', { askId, resolution: 'answered', optionIds }),
    delivered: (requestId: string, text: string, delivery: 'api' | 'restart' | 'type') =>
      row('user_message', { requestId, text, origin: 'crowbar', delivery }),
    sentInto: (requestId: string, text: string, turnId: string) =>
      row('user_message', { requestId, text, origin: 'crowbar', delivery: 'type' }, { turnId }),
  }
}

export function delta(
  id: string,
  n: number,
  text: string,
  extra: Partial<FeedDelta> = {},
): FeedDelta {
  return { id, turnId: 'turn-1', stream: 'answer', n, text, ...extra }
}

export function askItem(choice: Partial<AgentChoice> = {}, toolTarget = ''): AskItem {
  const id = choice.id ?? 'k1'
  return {
    kind: 'ask',
    id: askItemId(id),
    seq: choice.seq ?? 1,
    turnId: choice.turnId ?? 'turn-1',
    at: choice.at ?? '2026-08-18T12:00:00Z',
    scope: '',
    toolTarget,
    choice: {
      id,
      turnId: 'turn-1',
      seq: 1,
      kind: 'tool_permission',
      toolName: 'Bash',
      options: [{ id: 'allow', kind: 'allow', label: 'Allow' }],
      pending: true,
      answerable: true,
      at: '2026-08-18T12:00:00Z',
      ...choice,
    },
  }
}

export function seedFeed(chatId: string, rows: LedgerRow[] = []) {
  for (const row of rows) applyFeedFrame(chatId, { type: 'row', row })
  applyFeedFrame(chatId, { type: 'ready', epoch: 'test' })
}

export function spokenIn(chatId: string, reply = 'earlier turn'): LedgerRow[] {
  const l = ledger(chatId)
  return [l.start('turn-1'), l.text('turn-1', 'm1', 0, reply, true), l.end('turn-1')]
}

export function applyRows(feed: ChatFeed, rows: LedgerRow[]): ChatFeed {
  return rows.reduce(applyRow, feed)
}

const LIVE3 = resolve(import.meta.dirname, 'live3')

export function recordedRows(name: string, from: number, to: number): LedgerRow[] {
  return readFileSync(resolve(LIVE3, name), 'utf-8')
    .split('\n')
    .filter(Boolean)
    .map(
      (line) => JSON.parse(line.slice(line.indexOf(' ') + 1)) as { type: string; row?: LedgerRow },
    )
    .flatMap((frame) =>
      frame.row && frame.row.seq >= from && frame.row.seq <= to ? [frame.row] : [],
    )
}

export function subagentSessionRows(): LedgerRow[] {
  const file = resolve(import.meta.dirname, 'claude-subagent-session.rows.json')
  return JSON.parse(readFileSync(file, 'utf-8')) as LedgerRow[]
}
