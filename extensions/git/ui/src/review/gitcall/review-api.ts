import type { DiffScope } from '@/review/file/diff-scope'
import type { OpenThreadInput } from '@/review/thread/open-thread-input'
import type { ReplyToThreadInput } from '@/review/thread/action/reply-to-thread-input'
import type { ReviewFileSummary } from '@/review/file/review-file-summary'
import type { ReviewMessage } from '@/review/thread/review-message'
import type { ReviewThread } from '@/review/thread/review-thread'
import type { ReviewSubject } from '@/review/pane/title/review-subject'
import { callGit, GIT_ACTION } from './git-call'
import { DIFF_VIEW, diffArgs } from './review-window-api'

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

function mapMessage(message: WireMessage): ReviewMessage {
  return {
    id: message.id,
    author: message.author || null,
    isAgent: message.isAgent,
    body: message.body,
    createdAt: message.createdAt,
    providerId: message.providerId || undefined,
    chatId: message.chatId || undefined,
    avatarUrl: message.avatarUrl || undefined,
  }
}

function mapThread(thread: WireThread): ReviewThread {
  return {
    id: thread.id,
    filePath: thread.filePath,
    lineNumber: thread.lineNumber,
    startLine: thread.startLine || thread.lineNumber,
    endLine: thread.endLine || thread.lineNumber,
    side: SIDE_FROM_WIRE[thread.side],
    messages: (thread.messages ?? []).map(mapMessage),
    isResolved: thread.status === 'resolved',
  }
}

async function amendThread(action: string, args: object): Promise<ReviewThread> {
  return mapThread(await callGit<WireThread>(action, args))
}

export async function getReviewFiles(scope: DiffScope): Promise<ReviewFileSummary[]> {
  const raw = await callGit<ReviewFileSummary[] | null>(
    GIT_ACTION.diff,
    diffArgs(scope, DIFF_VIEW.files),
  )
  return raw ?? []
}

export async function listThreads(wsId: string): Promise<ReviewThread[]> {
  const raw = await callGit<WireThread[] | null>(GIT_ACTION.reviewList, { workspace: wsId })
  return (raw ?? []).map(mapThread)
}

export async function openThread(wsId: string, input: OpenThreadInput): Promise<ReviewThread> {
  const { line, side, ...rest } = input
  return amendThread(GIT_ACTION.reviewPost, {
    workspace: wsId,
    ...rest,
    lineNumber: line,
    side: SIDE_TO_WIRE[side],
  })
}

export async function replyToThread(
  wsId: string,
  threadId: string,
  input: ReplyToThreadInput | string,
): Promise<ReviewThread> {
  const payload: ReplyToThreadInput = typeof input === 'string' ? { body: input } : input
  return amendThread(GIT_ACTION.reviewReply, { workspace: wsId, thread: threadId, ...payload })
}

export async function resolveThread(wsId: string, threadId: string): Promise<ReviewThread> {
  return amendThread(GIT_ACTION.reviewResolve, {
    workspace: wsId,
    thread: threadId,
    resolved: true,
  })
}

export async function reopenThread(wsId: string, threadId: string): Promise<ReviewThread> {
  return amendThread(GIT_ACTION.reviewResolve, {
    workspace: wsId,
    thread: threadId,
    resolved: false,
  })
}

export async function deleteThread(wsId: string, threadId: string): Promise<void> {
  await callGit<unknown>(GIT_ACTION.reviewDeleteThread, { workspace: wsId, thread: threadId })
}

export async function deleteMessage(
  wsId: string,
  threadId: string,
  messageId: string,
): Promise<ReviewThread> {
  return amendThread(GIT_ACTION.reviewDeleteMessage, {
    workspace: wsId,
    thread: threadId,
    message: messageId,
  })
}

export async function editMessage(
  wsId: string,
  threadId: string,
  messageId: string,
  body: string,
): Promise<ReviewThread> {
  return amendThread(GIT_ACTION.reviewEditMessage, {
    workspace: wsId,
    thread: threadId,
    message: messageId,
    body,
  })
}

export async function getReviewSubject(scope: DiffScope): Promise<ReviewSubject> {
  const { title, branch, parent } = await callGit<ReviewSubject>(GIT_ACTION.status, {
    workspace: scope.wsId,
  })
  return { title, branch, parent }
}
