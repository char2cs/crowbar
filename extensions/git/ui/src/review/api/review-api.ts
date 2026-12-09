import type { ReviewMessage, ReviewThread } from '../types/review-thread'
import { callGit, GIT_ACTION } from './git-call'
import { DIFF_VIEW, diffArgs, type DiffScope } from './review-window-api'

type WireSide = 'left' | 'right'

interface WireMessage {
  id: string
  author?: string
  isAgent: boolean
  providerId?: string
  chatId?: string
  body: string
  createdAt: string
  avatarUrl?: string
}

interface WireThread {
  id: string
  filePath: string
  lineNumber: number
  startLine: number
  endLine: number
  side: WireSide
  status: 'open' | 'resolved'
  messages: WireMessage[] | null
  createdAt: string
}

const SIDE_TO_WIRE: Record<ReviewThread['side'], WireSide> = { old: 'left', new: 'right' }

const SIDE_FROM_WIRE: Record<WireSide, ReviewThread['side']> = { left: 'old', right: 'new' }

function mapMessage(m: WireMessage): ReviewMessage {
  return {
    id: m.id,
    author: m.author || null,
    isAgent: m.isAgent,
    body: m.body,
    createdAt: m.createdAt,
    providerId: m.providerId || undefined,
    chatId: m.chatId || undefined,
    avatarUrl: m.avatarUrl || undefined,
  }
}

export function mapThread(t: WireThread): ReviewThread {
  return {
    id: t.id,
    filePath: t.filePath,
    lineNumber: t.lineNumber,
    startLine: t.startLine || t.lineNumber,
    endLine: t.endLine || t.lineNumber,
    side: SIDE_FROM_WIRE[t.side],
    messages: (t.messages ?? []).map(mapMessage),
    isResolved: t.status === 'resolved',
  }
}

export interface ReviewFileSummary {
  path: string
  old_path?: string
  status: 'added' | 'modified' | 'deleted' | 'renamed' | 'untracked'
  additions: number
  deletions: number
  uncommitted: boolean
  staged: boolean
}

export async function getReviewFiles(scope: DiffScope): Promise<ReviewFileSummary[]> {
  const raw = await callGit<ReviewFileSummary[] | null>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.files),
  )
  return raw ?? []
}

export interface OpenThreadInput {
  filePath: string
  line: number
  startLine: number
  endLine: number
  side: 'old' | 'new'
  author?: string
  isAgent?: boolean
  body: string
}

export interface ReplyToThreadInput {
  author?: string
  isAgent?: boolean
  body: string
}

export async function listThreads(wsId: string): Promise<ReviewThread[]> {
  const raw = await callGit<WireThread[] | null>(GIT_ACTION.reviewList, { workspace: wsId })
  return (raw ?? []).map(mapThread)
}

export async function openThread(wsId: string, input: OpenThreadInput): Promise<ReviewThread> {
  const { line, side, ...rest } = input
  const raw = await callGit<WireThread>(GIT_ACTION.reviewPost, {
    workspace: wsId,
    ...rest,
    lineNumber: line,
    side: SIDE_TO_WIRE[side],
  })
  return mapThread(raw)
}

export async function replyToThread(
  wsId: string,
  threadId: string,
  input: ReplyToThreadInput | string,
): Promise<ReviewThread> {
  const payload: ReplyToThreadInput = typeof input === 'string' ? { body: input } : input
  const raw = await callGit<WireThread>(GIT_ACTION.reviewReply, {
    workspace: wsId,
    thread: threadId,
    ...payload,
  })
  return mapThread(raw)
}

export async function setThreadResolved(
  wsId: string,
  threadId: string,
  isResolved: boolean,
): Promise<ReviewThread> {
  const raw = await callGit<WireThread>(GIT_ACTION.reviewResolve, {
    workspace: wsId,
    thread: threadId,
    resolved: isResolved,
  })
  return mapThread(raw)
}

export async function deleteThread(wsId: string, threadId: string): Promise<void> {
  await callGit<unknown>(GIT_ACTION.reviewDeleteThread, { workspace: wsId, thread: threadId })
}

export async function deleteMessage(
  wsId: string,
  threadId: string,
  messageId: string,
): Promise<ReviewThread> {
  const raw = await callGit<WireThread>(GIT_ACTION.reviewDeleteMessage, {
    workspace: wsId,
    thread: threadId,
    message: messageId,
  })
  return mapThread(raw)
}

export async function editMessage(
  wsId: string,
  threadId: string,
  messageId: string,
  body: string,
): Promise<ReviewThread> {
  const raw = await callGit<WireThread>(GIT_ACTION.reviewEditMessage, {
    workspace: wsId,
    thread: threadId,
    message: messageId,
    body,
  })
  return mapThread(raw)
}
