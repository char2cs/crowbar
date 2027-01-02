import { JSON_HEADERS } from '@/features/agent/api/json-headers'
import { apiFetch } from '@/lib/api/fetch'
import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'
import { chatBaseOn } from '@/lib/workspace/capability-url'
import type { AgentPromptResult } from '@/features/agent/api/prompt/agent-prompt-result'
import type { SubmitAgentPromptOptions } from '@/features/agent/api/prompt/submit-agent-prompt-options'
import type { RetractReach } from '@/features/agent/api/chat/retract-reach'
import type { TakeBackRequest } from '@/features/agent/api/prompt/take-back-request'
import type { RetractAnswer } from '@/features/agent/api/choice/retract-answer'

const POST = 'POST'
const TAKEN_BY: Record<RetractReach, string> = { queued: 'unqueue', anywhere: 'retract' }

export async function answerChoice(
  wsId: string,
  chatId: string,
  choiceId: string,
  answer: { optionIds: string[]; content?: unknown },
): Promise<void> {
  const body = JSON.stringify({ optionIds: answer.optionIds, content: answer.content })
  await apiFetch<unknown>(
    `${chatBase(wsId)}/${encodeURIComponent(chatId)}` +
      `/choices/${encodeURIComponent(choiceId)}/answer`,
    { method: POST, headers: JSON_HEADERS, body },
  )
}

export async function submitAgentPrompt(
  options: SubmitAgentPromptOptions,
): Promise<AgentPromptResult> {
  const { wsId, id, text, clientRequestId, provider, model, effort, retryOf } = options
  return apiFetch<AgentPromptResult>(`${chatBase(wsId)}/${encodeURIComponent(id)}/prompts`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ text, clientRequestId, provider, model, effort, retryOf }),
  })
}

export async function retractPrompt(
  wsId: string,
  chatId: string,
  { requestId, takeBack, reach }: TakeBackRequest,
): Promise<RetractAnswer> {
  const prompt = `${chatBase(wsId)}/${encodeURIComponent(chatId)}/prompts/${encodeURIComponent(requestId)}`
  const query = new URLSearchParams({ takeBack })
  return apiFetch<RetractAnswer>(`${prompt}/${TAKEN_BY[reach]}?${query}`, { method: POST })
}

export async function sendQueued(wsId: string, chatId: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(chatId)}/queue/send`, {
    method: POST,
  })
}

export async function setChatPermissionLevel(
  wsId: string,
  chatId: string,
  level: PermissionLevel,
): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(chatId)}/permission-level`, {
    method: 'PUT',
    headers: JSON_HEADERS,
    body: JSON.stringify({ level }),
  })
}

export async function switchProvider(
  wsId: string,
  id: string,
  provider: string,
  surface?: LandingChatPresentation,
): Promise<string> {
  const res = await apiFetch<{ id: string }>(`${chatBase(wsId)}/${encodeURIComponent(id)}/switch`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ provider, ...(surface && { surface }) }),
  })
  return res.id
}

export async function resumeChat(wsId: string, id: string): Promise<string> {
  const res = await apiFetch<{ id: string }>(`${chatBase(wsId)}/${encodeURIComponent(id)}/resume`, {
    method: POST,
  })
  return res.id
}

export async function compactChat(wsId: string, id: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/compact`, {
    method: POST,
  })
}

export async function stopShell(wsId: string, id: string, shellId: string): Promise<void> {
  await apiFetch<unknown>(
    `${chatBase(wsId)}/${encodeURIComponent(id)}/shells/${encodeURIComponent(shellId)}/stop`,
    { method: POST },
  )
}

export async function answerTerminalWait(
  wsId: string,
  chatId: string,
  answerId: string,
): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(chatId)}/terminal-wait/answer`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ answerId }),
  })
}

export async function stopChat(wsId: string, id: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/stop`, {
    method: POST,
  })
}

export async function killChat(hostId: string, chatId: string): Promise<void> {
  await apiFetch<unknown>(`${chatBaseOn(hostId, chatId)}/kill`, { method: POST })
}

export async function switchToTerminal(wsId: string, id: string): Promise<string> {
  const res = await apiFetch<{ id: string }>(
    `${chatBase(wsId)}/${encodeURIComponent(id)}/switch-to-terminal`,
    { method: POST },
  )
  return res.id
}

export async function switchToNative(wsId: string, id: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/switch-to-native`, {
    method: POST,
  })
}

export async function renameChat(wsId: string, id: string, title: string): Promise<void> {
  await apiFetch<unknown>(`${chatBase(wsId)}/${encodeURIComponent(id)}/rename`, {
    method: POST,
    headers: JSON_HEADERS,
    body: JSON.stringify({ title }),
  })
}

export async function setChatPlacement(
  wsId: string,
  chatId: string,
  move: { parentId: string; index: number; requestId: string },
): Promise<{ id: string }> {
  return apiFetch<{ id: string }>(`${chatBase(wsId)}/${encodeURIComponent(chatId)}/placement`, {
    method: 'PATCH',
    headers: JSON_HEADERS,
    body: JSON.stringify(move),
  })
}
