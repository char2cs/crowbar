import { mapChoice } from '@/features/agent/api/usage/agent-chat-activity'
import { askNote } from '@/features/agent/composer/choice/ask/ask-labels'
import { dropAnswerDraft } from '@/features/agent/composer/draft/persist/answer-draft'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { RowKind } from '@/features/agent/api/row/row-kind'
import type { FeedFold } from '@/features/agent/stores/fold/feed-fold'
import {
  askItemId,
  subagentItemId,
  toolItemId,
  toolStatus,
} from '@/features/agent/stores/item/transcript-items'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { ToolStatus } from '@/features/agent/stores/item/status/tool-status'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import { addressSubagent, openSpawn } from '@/features/agent/stores/fold/ledger/fold-subagents'
import { endCall, noteCall } from '@/features/agent/stores/fold/ledger/fold-rounds'
import { toolFamily } from '@/features/agent/transcript/lib/tool-family'

type Apply<K extends RowKind> = (fold: FeedFold, row: LedgerRow<K>) => void

export const markOutput = (fold: FeedFold, row: LedgerRow) => {
  if (row.scope || !row.turnId) return
  if (fold.facts.output[row.turnId]) return
  fold.record('output')[row.turnId] = true
}

function newTool(
  row: LedgerRow<'tool_call'>,
  body: ToolItem['body'],
  status: ToolItem['status'],
  fullSeq: number | undefined,
): ToolItem {
  return {
    kind: 'tool',
    id: toolItemId(row.body.toolId),
    seq: row.seq,
    turnId: row.turnId,
    at: row.at,
    toolId: row.body.toolId,
    scope: row.scope ?? '',
    body,
    status,
    family: toolFamily(body),
    fullSeq,
  }
}

function upsertTool(fold: FeedFold, row: LedgerRow<'tool_call'>) {
  const scope = row.scope ?? ''
  const id = toolItemId(row.body.toolId)
  const known = fold.item<ToolItem>(id)
  const body = known ? { ...known.body, ...row.body } : row.body
  const status = toolStatus(row.body, known?.status)
  const fullSeq = row.trimmed?.length
    ? row.seq
    : row.body.diff || row.body.output
      ? undefined
      : known?.fullSeq
  fold.put(known ? { ...known, body, status, fullSeq } : newTool(row, body, status, fullSeq))
  markOutput(fold, row)
  if (!known) fold.place(id, scope)
}

export const applyToolCall: Apply<'tool_call'> = (fold, row) => {
  const { toolId } = row.body
  const spawns = toolFamily(row.body) === 'subagent' || !!fold.item(subagentItemId(toolId))
  noteCall(fold, row, spawns ? subagentItemId(toolId) : toolItemId(toolId))
  if (spawns) {
    markOutput(fold, row)
    openSpawn(fold, row, toolId, row.body.title)
    return
  }
  if (row.body.addressesScope) addressSubagent(fold, row)
  upsertTool(fold, row)
}

type AskRow = LedgerRow<'ask'>

function askChoice(row: AskRow) {
  const { body } = row
  return mapChoice({
    id: body.askId,
    turnId: row.turnId ?? '',
    seq: row.seq,
    kind: body.kind ?? body.event,
    toolName: body.toolName,
    title: body.title,
    question: body.question,
    mode: body.mode,
    multi: body.multi,
    options: body.options ?? [],
    questions: body.questions,
    schema: body.schema === undefined ? undefined : JSON.stringify(body.schema),
    pending: true,
    answerable: body.answerable,
    at: row.at,
  })
}

function askItem(row: AskRow, known: AskItem | undefined, tool: ToolItem | undefined): AskItem {
  const { body } = row
  return {
    kind: 'ask',
    id: askItemId(body.askId),
    seq: known?.seq ?? row.seq,
    turnId: row.turnId,
    at: row.at,
    scope: row.scope ?? '',
    choice: askChoice(row),
    toolTarget: tool?.body.target || body.toolTarget || '',
    toolId: body.toolId,
    toolInput: body.toolInput,
    toolInputTruncated: body.toolInputTruncated,
    mcpServer: body.mcpServer || tool?.body.mcpServer,
    family: tool?.family,
    detail: body.detail,
  }
}

export const applyAsk: Apply<'ask'> = (fold, row) => {
  const { body } = row
  const id = askItemId(body.askId)
  const known = fold.item<AskItem>(id)
  const tool = body.toolId ? fold.item<ToolItem>(toolItemId(body.toolId)) : undefined
  fold.put(askItem(row, known, tool))
  if (!fold.facts.openAsks.includes(id)) fold.set('openAsks', [...fold.facts.openAsks, id])
  if (tool && tool.askId !== id) fold.put({ ...tool, askId: id })
  if (!known && !body.toolId) fold.place(id, row.scope ?? '')
}

function settleTool(fold: FeedFold, tool: ToolItem, status: ToolStatus, choice: AgentChoice) {
  fold.put({ ...tool, status, askId: undefined, askNote: askNote(choice) })
  if (status === 'declined' && !tool.scope) endCall(fold, tool.turnId ?? '', tool.toolId)
}

function resolveAsk(fold: FeedFold, row: LedgerRow<'ask_resolved'>, known: AskItem) {
  const id = known.id
  const choice = {
    ...known.choice,
    pending: false,
    resolution: row.body.resolution,
    resolvedAt: row.at,
    answeredOptionIds: row.body.optionIds,
  }
  fold.put({ ...known, choice })
  fold.set('decidedAsks', [...fold.facts.decidedAsks.filter((other) => other !== id), id])
  const picked = new Set(row.body.optionIds)
  const denied =
    row.body.resolution === 'refused' ||
    known.choice.options.some((o) => o.kind === 'deny' && picked.has(o.id))
  const tool = known.toolId ? fold.item<ToolItem>(toolItemId(known.toolId)) : undefined
  if (!tool) return
  const status = denied && tool.status === 'running' ? 'declined' : tool.status
  settleTool(fold, tool, status, choice)
}

export const applyAskResolved: Apply<'ask_resolved'> = (fold, row) => {
  const id = askItemId(row.body.askId)
  const known = fold.item<AskItem>(id)
  if (known) resolveAsk(fold, row, known)
  dropAnswerDraft({ chatId: row.chatId, choiceId: row.body.askId })
  const openAsks = fold.facts.openAsks.filter((other) => other !== id)
  if (openAsks.length !== fold.facts.openAsks.length) fold.set('openAsks', openAsks)
}
